package zrouter

import "strings"

type node struct {
	prefix   string
	indices  []byte
	children []*node
	param    *node
	catchAll *node
	name     string
	handler  Handle
}

func (n *node) add(path string, h Handle) {
	full := path
	for {
		if path == "" {
			if n.handler != nil {
				panic("zrouter: duplicate route " + full)
			}
			n.handler = h
			return
		}
		switch path[0] {
		case ':':
			end := strings.IndexByte(path, '/')
			if end < 0 {
				end = len(path)
			}
			name := path[1:end]
			if name == "" {
				panic("zrouter: empty parameter name in " + full)
			}
			if n.param == nil {
				n.param = &node{name: name}
			} else if n.param.name != name {
				panic("zrouter: conflicting parameter:" + name + " vs:" + n.param.name + " in " + full)
			}
			n, path = n.param, path[end:]
		case '*':
			if strings.IndexByte(path, '/') >= 0 {
				panic("zrouter: catch-all must be the last segment in " + full)
			}
			if n.catchAll != nil {
				panic("zrouter: duplicate catch-all in " + full)
			}
			n.catchAll = &node{name: path[1:], handler: h}
			return
		default:
			i := strings.IndexByte(string(n.indices), path[0])
			if i < 0 {
				end := strings.IndexAny(path, ":*")
				if end < 0 {
					end = len(path)
				}
				child := &node{prefix: path[:end]}
				n.indices = append(n.indices, path[0])
				n.children = append(n.children, child)
				n, path = child, path[end:]
				continue
			}
			child := n.children[i]
			l := lcp(path, child.prefix)
			if l < len(child.prefix) {
				tail := *child
				tail.prefix = child.prefix[l:]
				*child = node{
					prefix:   child.prefix[:l],
					indices:  []byte{tail.prefix[0]},
					children: []*node{&tail},
				}
			}
			n, path = child, path[l:]
		}
	}
}

func (n *node) lookup(path string, ps *Params) Handle {
	if path == "" && n.handler != nil {
		return n.handler
	}

	// 1. static
	if path != "" {
		for i, c := range n.indices { // a few bytes: linear scan beats a map
			if c == path[0] {
				child := n.children[i]
				if strings.HasPrefix(path, child.prefix) {
					if h := child.lookup(path[len(child.prefix):], ps); h != nil {
						return h
					}
				}
				break
			}
		}
	}

	// 2. param: one non-empty segment
	if p := n.param; p != nil && path != "" && path[0] != '/' {
		end := strings.IndexByte(path, '/')
		if end < 0 {
			end = len(path)
		}
		mark := len(*ps)
		*ps = append(*ps, Param{Key: p.name, Value: path[:end]})
		if h := p.lookup(path[end:], ps); h != nil {
			return h
		}
		*ps = (*ps)[:mark] // backtrack: forget the param we just recorded
	}

	// 3. catch-all: the rest of the path, possibly empty
	if c := n.catchAll; c != nil {
		*ps = append(*ps, Param{Key: c.name, Value: path})
		return c.handler
	}

	return nil
}

func lcp(a, b string) int {
	n := min(len(a), len(b))
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}
