package redact

import "go.yaml.in/yaml/v4"

// Resolve returns a copy of n without anchors, aliases and merge keys: what is
// behind them is written out where it is used, as a decoder sees it. Comments
// are left out, an old token may be in one.
func Resolve(n *yaml.Node) *yaml.Node {
	return resolver{}.node(n)
}

// resolver holds the nodes it is inside of, to stop at an alias to one of them.
type resolver map[*yaml.Node]bool

func (r resolver) node(n *yaml.Node) *yaml.Node {
	if n == nil {
		return nil
	}
	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	if n == nil || r[n] {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
	}
	r[n] = true
	defer delete(r, n)
	out := *n
	out.Anchor, out.Content = "", nil
	out.HeadComment, out.LineComment, out.FootComment = "", "", ""
	if n.Kind != yaml.MappingNode {
		for _, c := range n.Content {
			out.Content = append(out.Content, r.node(c))
		}
		return &out
	}
	var merged []*yaml.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := r.node(n.Content[i]), r.node(n.Content[i+1])
		switch {
		case k.ShortTag() != "!!merge":
			out.Content = append(out.Content, k, v)
		case v.Kind == yaml.SequenceNode:
			merged = append(merged, v.Content...)
		default:
			merged = append(merged, v)
		}
	}
	for _, m := range merged { // own keys win, then the first one merged
		mergeInto(&out, m)
	}
	return &out
}

func mergeInto(out, m *yaml.Node) {
	if m.Kind != yaml.MappingNode {
		return
	}
	have := map[string]bool{}
	for i := 0; i < len(out.Content); i += 2 {
		have[out.Content[i].Value] = true
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if !have[m.Content[i].Value] {
			out.Content = append(out.Content, m.Content[i], m.Content[i+1])
		}
	}
}
