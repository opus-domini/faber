package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"reflect"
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
	cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestRequirementsDelivery$", "--", after)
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

func TestRequirementsDelivery(t *testing.T) {
	if os.Getenv("FABER_TEST_EDIT_CHILD") == "1" {
		var out io.Writer = os.Stdout
		if os.Getenv("FABER_TEST_EDIT_BARRIER") == "1" {
			out = replyBarrier{os.NewFile(3, "ready"), os.NewFile(4, "resume")}
		}
		os.Exit(execute(t.Context(), os.Stdin, out, os.Stderr, publishArgs(os.Args[len(os.Args)-1]), defaultDeps()))
	}
	draftProject(t, completeDraft)
	req := "[" + keyCell + "]"
	preview := previewDraft(t, completeDraft, req, cellGrant)
	wanted := strings.Replace(completeDraft, "NG-1 |  malformed ID", "NG-1 |  malformed identifier", 1)
	rival := strings.Replace(completeDraft, "NG-1 |  malformed ID", "NG-1 |  peer decision", 1)
	truncated := editWorker(t, preview.Raw[:len(preview.Raw)-20], preview.Review)
	if out, err := truncated.Output(); err == nil || truncated.ProcessState.ExitCode() != 64 || !json.Valid(out) {
		t.Fatal(err, string(out))
	}
	assertFile(t, scopeFile, completeDraft)
	putFile(t, scopeFile, rival)
	first := cliResult(t, 0, "requirements", "show", workflowID, "--item", "AC-10", "--json")
	putFile(t, scopeFile, completeDraft)
	preview = previewDraft(t, completeDraft, req, cellGrant)
	child := editWorker(t, preview.Raw, preview.Review)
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
	assertFile(t, scopeFile, wanted)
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
	assertFile(t, scopeFile, wanted)
	check := cliResult(t, 0, "requirements", "check", workflowID, "--json")
	if !strings.Contains(check, preview.After) {
		t.Fatal(check)
	}
	putFile(t, scopeFile, rival)
	if second := cliResult(t, 0, "requirements", "show", workflowID, "--item", "AC-10", "--json"); second != first {
		t.Fatal(second)
	}
	putFile(t, scopeFile, completeDraft)
	preview = previewDraft(t, completeDraft, req, cellGrant)
	broken := &partialWrite{}
	rc := execute(t.Context(), strings.NewReader(preview.Raw), broken, io.Discard, publishArgs(preview.Review), defaultDeps())
	if rc != 1 || broken.calls != 1 {
		t.Fatal(rc, broken.calls)
	}
	assertFile(t, scopeFile, wanted)
}

func TestRequirementsPublication(t *testing.T) {
	t.Run("contention requires inspection", func(t *testing.T) {
		draftProject(t, completeDraft)
		input := "[" + addGoal + "]"
		e := previewDraft(t, completeDraft, input, goalGrant)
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
		reply := refusedEdit(t, 1, "draft_locked", e.Raw, publishArgs(e.Review)...)
		if strings.Contains(reply.Message, "Run this command again") || !strings.Contains(reply.Hint, "Inspect") {
			t.Fatal(reply)
		}
	})
	t.Run("two processes", func(t *testing.T) {
		draftProject(t, completeDraft)
		var workers []*exec.Cmd
		var replies [2]bytes.Buffer
		digests := map[string]bool{digest(completeDraft): true}
		for i, name := range []string{"First", "Second"} {
			input := "[" + strings.Replace(addGoal, "A goal", name, 1) + "]"
			e := previewDraft(t, completeDraft, input, goalGrant)
			digests[e.After] = true
			w := editWorker(t, e.Raw, e.Review)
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
			data, err := os.ReadFile(scopeFile)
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
						current, err := os.ReadFile(scopeFile)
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
		draftProject(t, completeDraft)
		input := "[" + addGoal + "]"
		e := previewDraft(t, completeDraft, input, goalGrant)
		reader, writer := io.Pipe()
		defer writer.Close()
		result := make(chan int, 1)
		go func() {
			result <- execute(t.Context(), reader, io.Discard, io.Discard, publishArgs(e.Review), defaultDeps())
		}()
		if _, err := io.WriteString(writer, e.Raw[:1]); err != nil {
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
		putFile(t, scopeFile, strings.Replace(completeDraft, "NG-10a", "Other", 1))
		lock.Close()
		if _, err := io.WriteString(writer, e.Raw[1:]); err != nil {
			t.Fatal(err)
		}
		writer.Close()
		if rc := <-result; rc != 1 {
			t.Fatal(rc)
		}
		assertFile(t, scopeFile, strings.Replace(completeDraft, "NG-10a", "Other", 1))
	})
	for _, event := range []string{"execution", "manifest", "research", "mode", "identity", "symlink"} {
		t.Run(event, func(t *testing.T) {
			draftProject(t, completeDraft)
			if err := os.Chmod(scopeFile, 0644); err != nil {
				t.Fatal(err)
			}
			cliResult(t, 0, "research", "new", workflowID)
			e := previewDraft(t, completeDraft, "["+addGoal+"]", goalGrant)
			var err error
			switch event {
			case "execution":
				putFile(t, workflowDir+"execution.md", "")
			case "manifest":
				putFile(t, ".faber.json", "{}")
			case "research":
				putFile(t, workflowDir+"research.md", "peer edit")
			case "mode":
				err = os.Chmod(scopeFile, 0600)
			case "identity", "symlink":
				if err := os.Rename(scopeFile, scopeFile+".peer"); err != nil {
					t.Fatal(err)
				}
				if event == "identity" {
					putFile(t, scopeFile, completeDraft)
				} else {
					err = os.Symlink("requirements.md.peer", scopeFile)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			before := projectTree(t)
			var out bytes.Buffer
			rc := execute(t.Context(), strings.NewReader(e.Raw), &out, io.Discard, publishArgs(e.Review), defaultDeps())
			if rc != 1 || !json.Valid(out.Bytes()) || !reflect.DeepEqual(before, projectTree(t)) {
				t.Fatal(event, rc, out.String())
			}
		})
	}
}

func TestRequirementsPermissions(t *testing.T) {
	for _, mode := range []os.FileMode{0640, 0751, os.ModeSetuid | 0750, os.ModeSetgid | 0750, os.ModeSticky | 0750} {
		t.Run(mode.String(), func(t *testing.T) {
			draftProject(t, completeDraft)
			if err := os.Chmod(scopeFile, mode); err != nil {
				t.Fatal(err)
			}
			before, err := os.Lstat(scopeFile)
			if err != nil || before.Mode() != mode {
				t.Fatal(before, err)
			}
			req := "[" + addGoal + "]"
			if mode != mode.Perm() {
				got := refusedEdit(t, 1, "draft_locked", req, previewArgs(goalGrant, "--dry-run")...)
				if !strings.Contains(got.Message, "special") {
					t.Fatal(got)
				}
				after, err := os.Lstat(scopeFile)
				if err != nil || !os.SameFile(before, after) || after.Mode() != mode {
					t.Fatal(after, err)
				}
				assertFile(t, scopeFile, completeDraft)
				return
			}
			e := previewDraft(t, completeDraft, req, goalGrant)
			callEdit(t, 0, e.Raw, publishArgs(e.Review)...)
			after, err := os.Lstat(scopeFile)
			if err != nil || os.SameFile(before, after) || after.Mode() != mode {
				t.Fatal(after, err)
			}
			assertFile(t, scopeFile, strings.Replace(completeDraft, "Protect the customer.", "Protect the customer.\n- G-02: A goal.", 1))
		})
	}
}
