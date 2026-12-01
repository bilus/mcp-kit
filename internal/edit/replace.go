package edit

// Replace returns content with each place that the object selects replaced by text.
func (o Object) Replace(content []byte, text string) ([]byte, error) {
	spans, err := o.Spans(content)
	if err != nil {
		return nil, err
	}
	return splice(content, spans, []byte(text)), nil
}

// splice returns content with text in place of each span. The spans are in
// order and do not overlap.
func splice(content []byte, spans []Span, text []byte) []byte {
	out := make([]byte, 0, len(content)+len(spans)*len(text))
	at := 0
	for _, s := range spans {
		out = append(out, content[at:s.Start]...)
		out = append(out, text...)
		at = s.End
	}
	return append(out, content[at:]...)
}
