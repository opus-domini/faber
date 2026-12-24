package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/opus-domini/faber/internal/safefs"
)

// Run the real command tree in another process, with pipes controlled by
// the parent. The optional barrier is reached only at the first reply.
func editWorker(t *testing.T, input, after string) *exec.Cmd {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestAuthorDelivery$", "--", after)
	cmd.Env = append(os.Environ(), "FABER_TEST_EDIT_CHILD=1")
	cmd.Stdin = strings.NewReader(input)
	return cmd
}

type replyBarrier struct{ ready, resume *os.File }

func (w replyBarrier) Write(p []byte) (int, error) {
	if _, err := w.ready.Write([]byte{1}); err != nil {
		return 0, err
	}
	if _, err := io.ReadFull(w.resume, make([]byte, 1)); err != nil {
		return 0, err
	}
	return os.Stdout.Write(p)
}

type partialWrite struct{ calls int }

func (w *partialWrite) Write(p []byte) (int, error) { w.calls++; return len(p) - 1, nil }

func TestAuthorDelivery(t *testing.T) {
	if os.Getenv("FABER_TEST_EDIT_CHILD") == "1" {
		var out io.Writer = os.Stdout
		if os.Getenv("FABER_TEST_EDIT_BARRIER") == "1" {
			out = replyBarrier{os.NewFile(3, "ready"), os.NewFile(4, "resume")}
		}
		os.Exit(execute(t.Context(), os.Stdin, out, os.Stderr, publishArgs(os.Args[len(os.Args)-1]), defaultDeps()))
	}
	original := guideProject(t)
	preview := previewGuide(t)
	wanted := preview.Proposal.Files[0].After
	truncated := editWorker(t, preview.raw[:len(preview.raw)-20], preview.Review)
	if out, err := truncated.Output(); err == nil || truncated.ProcessState.ExitCode() != 64 || !json.Valid(out) {
		t.Fatal(err, string(out))
	}
	assertFile(t, testSidebar, original)
	child := editWorker(t, preview.raw, preview.Review)
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer read.Close()
	wait, resume, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer resume.Close()
	child.ExtraFiles = []*os.File{write, wait}
	child.Env = append(child.Env, "FABER_TEST_EDIT_BARRIER=1")
	output, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	write.Close()
	wait.Close()
	if _, err := io.ReadFull(read, make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	assertFile(t, testSidebar, wanted)
	// The lock must already be available while the reply pipe is blocked.
	dir, err := os.OpenRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	lock, err := safefs.Lock(dir)
	if err != nil {
		t.Fatal(err)
	}
	lock.Close()
	if err := output.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := resume.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err == nil || child.ProcessState.Success() {
		t.Fatal("broken pipe was acknowledged")
	}
	assertFile(t, testSidebar, wanted)
	putFile(t, testSidebar, original)
	preview = previewGuide(t)
	broken := &partialWrite{}
	rc := execute(t.Context(), strings.NewReader(preview.raw), broken, io.Discard, publishArgs(preview.Review), defaultDeps())
	if rc != 1 || broken.calls != 1 {
		t.Fatal(rc, broken.calls)
	}
	assertFile(t, testSidebar, wanted)
}

func TestAuthorContention(t *testing.T) {
	t.Run("contention requires inspection", func(t *testing.T) {
		guideProject(t)
		e := previewGuide(t)
		root, err := os.OpenRoot(".")
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		lock, err := safefs.Lock(root)
		if err != nil {
			t.Fatal(err)
		}
		defer lock.Close()
		reply := refusedEdit(t, 1, "draft_locked", e.raw, publishArgs(e.Review)...)
		if strings.Contains(reply.Message, "Run this command again") || !strings.Contains(reply.Message, "reconcile") {
			t.Fatal(reply)
		}
	})
	t.Run("two processes", func(t *testing.T) {
		original := guideProject(t)
		var workers []*exec.Cmd
		var replies [2]bytes.Buffer
		digests := map[string]bool{digest(original): true}
		for i, e := range []portalProposal{previewGuide(t), previewLink(t, clockInput, clockGrant)} {
			digests[e.Proposal.Files[0].AfterDigest] = true
			w := editWorker(t, e.raw, e.Review)
			w.Stdout = &replies[i]
			workers = append(workers, w)
		}
		for _, w := range workers {
			if err := w.Start(); err != nil {
				t.Fatal(err)
			}
		}
		var group sync.WaitGroup
		for _, w := range workers {
			group.Go(func() {
				if err := w.Wait(); err != nil && w.ProcessState.ExitCode() != 1 {
					t.Error(err)
				}
			})
		}
		done := make(chan struct{})
		go func() { group.Wait(); close(done) }()
		for {
			data, err := os.ReadFile(testSidebar)
			if err != nil || !digests[digest(string(data))] {
				t.Fatal("partial publication", err)
			}
			select {
			case <-done:
				if workers[0].ProcessState.Success() == workers[1].ProcessState.Success() {
					t.Fatal(replies)
				}
				for i, w := range workers {
					if !json.Valid(replies[i].Bytes()) {
						t.Fatal(&replies[i])
					}
					if w.ProcessState.Success() {
						var e authorReceipt
						if err := json.Unmarshal(replies[i].Bytes(), &e); err != nil {
							t.Fatal(err)
						}
						current, err := os.ReadFile(testSidebar)
						if err != nil || !e.OK || len(e.Files) != 1 || e.Files[0].After != digest(string(current)) {
							t.Fatal(err, e)
						}
					} else if !strings.Contains(replies[i].String(), "stale_dependency") && !strings.Contains(replies[i].String(), "draft_locked") {
						t.Fatal(&replies[i])
					}
				}
				return
			default:
			}
		}
	})
	t.Run("stdin before lock", func(t *testing.T) {
		guideProject(t)
		e := previewGuide(t)
		reader, writer := io.Pipe()
		defer writer.Close()
		result := make(chan int, 1)
		go func() {
			result <- execute(t.Context(), reader, io.Discard, io.Discard, publishArgs(e.Review), defaultDeps())
		}()
		if _, err := io.WriteString(writer, e.raw[:1]); err != nil {
			t.Fatal(err)
		}
		root, err := os.OpenRoot(".")
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		lock, err := safefs.Lock(root)
		if err != nil {
			t.Fatal(err)
		}
		peer := e.Proposal.Files[0].Before + "\n<!-- peer -->\n"
		putFile(t, testSidebar, peer)
		lock.Close()
		if _, err := io.WriteString(writer, e.raw[1:]); err != nil {
			t.Fatal(err)
		}
		writer.Close()
		if rc := <-result; rc != 1 {
			t.Fatal(rc)
		}
		assertFile(t, testSidebar, peer)
	})
}

func TestAuthorPermissions(t *testing.T) {
	for _, mode := range []os.FileMode{0640, 0751, os.ModeSetuid | 0750, os.ModeSetgid | 0750, os.ModeSticky | 0750} {
		t.Run(mode.String(), func(t *testing.T) {
			original := guideProject(t)
			if err := os.Chmod(testSidebar, mode); err != nil {
				t.Fatal(err)
			}
			before, err := os.Lstat(testSidebar)
			if err != nil || before.Mode() != mode {
				t.Fatal(before, err)
			}
			if mode != mode.Perm() {
				if got := callEdit(t, 1, guideInput, previewArgs("--dry-run")...); !strings.Contains(got, "special mode bits") {
					t.Fatal(got)
				}
				after, err := os.Lstat(testSidebar)
				if err != nil || !os.SameFile(before, after) || after.Mode() != mode {
					t.Fatal(after, err)
				}
				assertFile(t, testSidebar, original)
				return
			}
			e := previewGuide(t)
			callEdit(t, 0, e.raw, publishArgs(e.Review)...)
			after, err := os.Lstat(testSidebar)
			if err != nil || os.SameFile(before, after) || after.Mode() != mode {
				t.Fatal(after, err)
			}
			assertFile(t, testSidebar, e.Proposal.Files[0].After)
		})
	}
}
