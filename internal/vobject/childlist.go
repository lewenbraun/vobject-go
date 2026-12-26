package vobject

import "slices"

type childGroup struct {
	name  string
	nodes []Node
}

type childList struct {
	groups []*childGroup
}

func (l *childList) add(node Node) {
	if group := l.group(node.Name()); group != nil {
		group.nodes = append(group.nodes, node)

		return
	}

	l.groups = append(l.groups, &childGroup{name: node.Name(), nodes: []Node{node}})
}

func (l *childList) group(name string) *childGroup {
	for _, group := range l.groups {
		if group.name == name {
			return group
		}
	}

	return nil
}

func (l *childList) named(name string) []Node {
	if group := l.group(name); group != nil {
		return slices.Clone(group.nodes)
	}

	return []Node{}
}

func (l *childList) removeNamed(name string) {
	l.groups = slices.DeleteFunc(l.groups, func(group *childGroup) bool {
		return group.name == name
	})
}

func (l *childList) removeNode(node Node) bool {
	group := l.group(node.Name())
	if group == nil {
		return false
	}

	index := slices.Index(group.nodes, node)
	if index < 0 {
		return false
	}

	group.nodes = slices.Delete(group.nodes, index, index+1)

	return true
}

func (l *childList) all() []Node {
	flat := []Node{}
	for _, group := range l.groups {
		flat = append(flat, group.nodes...)
	}

	return flat
}
