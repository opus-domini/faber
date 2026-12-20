package spec

import "fmt"

// Resolve source coordinates before locating the same edit in the output.
// Earlier operations may have moved or shortened a neighboring passage.
func (c *RequirementChange) locateSource(idx *draftIndex) error {
	item := idx.byID[c.ID]
	if c.Op == removeItem && item != nil {
		c.Line, c.EndLine, c.Effects = item.Line, item.EndLine, item.Links
		return nil
	}
	if len(c.PriorCitations) == 0 && c.Op != responseRemove {
		return nil
	}
	var delta int
	switch {
	case c.Kind == fieldKind:
		prior, err := idx.doc.focusField(c.ID)
		if err != nil || len(prior.Links) == 0 {
			return fmt.Errorf("cannot locate the original citations in %s", c.ID)
		}
		delta = prior.Links[0].Line - c.PriorCitations[0].Line
	case item == nil:
		return fmt.Errorf("cannot locate the original passage in %s", c.ID)
	case c.Op == responseRemove || c.Op == responseReplace:
		response, err := item.selectResponse(c.Selector["kind"], c.Old)
		if err != nil {
			return err
		}
		delta = response.Line - c.EditLine
		if c.Op == responseRemove {
			c.EditLine = response.Line
		}
	default:
		delta = item.Line - c.Line
	}
	c.shiftSource(delta)
	return nil
}

func (c *RequirementChange) shiftSource(delta int) {
	for i := range c.PriorCitations {
		c.PriorCitations[i].Line += delta
	}
	for i, link := range c.Effects {
		if link.Relation == uncitesReference {
			c.Effects[i].Line += delta
		}
	}
}

// Removed citations keep their source coordinates.
func (c *RequirementChange) shiftEffects(delta int) {
	for i, link := range c.Effects {
		if link.Line > 0 && link.Relation != uncitesReference {
			c.Effects[i].Line += delta
		}
	}
}

func (c *RequirementChange) locateResult(idx *draftIndex) error {
	if c.Kind == fieldKind {
		field, err := idx.doc.focusField(c.ID)
		if err != nil {
			return err
		}
		c.shiftEffects(field.Line - c.Line)
		c.Line, c.EndLine, c.Links = field.Line, field.EndLine, field.Links
		return nil
	}
	item := idx.byID[c.ID]
	if item == nil {
		return nil // Removed declaration.
	}
	delta := item.Line - c.Line
	// Removing a sibling can also move the response within the same risk.
	if c.Op == responseAdd || c.Op == responseReplace {
		response, err := item.selectResponse(c.Selector["kind"], c.New)
		if err != nil {
			return err
		}
		delta = response.Line - c.EditLine
	}
	if c.EditLine != 0 && c.Op != responseRemove {
		c.EditLine += delta
	}
	c.shiftEffects(delta)
	c.Line, c.EndLine, c.Links = item.Line, item.EndLine, item.Links
	return nil
}
