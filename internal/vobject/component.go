package vobject

import (
	"errors"
	"strings"

	"github.com/lewenbraun/vobject/internal/ascii"
)

const (
	groupSeparator = "."
	beginPrefix    = "BEGIN:"
	endPrefix      = "END:"
	lineBreak      = "\r\n"
)

var ErrNotAChild = errors.New("vobject: the node is not a child of this component")

type Component struct {
	name     string
	root     *Document
	parent   *Component
	children childList
}

func NewComponent(root *Document, name string) *Component {
	return &Component{name: ascii.Upper(name), root: root}
}

func (c *Component) Name() string {
	return c.name
}

func (c *Component) Parent() *Component {
	return c.parent
}

func (c *Component) attachTo(parent *Component) {
	c.parent = parent
}

func (c *Component) AddProperty(name, value string) *Property {
	property := c.root.CreateProperty(name, "")
	property.AssignParts([]string{value})
	c.Add(property)

	return property
}

func (c *Component) ReplaceProperty(name, value string) *Property {
	c.RemoveNamed(name)

	return c.AddProperty(name, value)
}

func (c *Component) Add(node Node) {
	node.attachTo(c)
	c.children.add(node)
}

func (c *Component) Remove(node Node) error {
	if !c.children.removeNode(node) {
		return ErrNotAChild
	}

	return nil
}

func (c *Component) RemoveNamed(name string) {
	if !strings.Contains(name, groupSeparator) {
		c.children.removeNamed(ascii.Upper(name))

		return
	}

	for _, node := range c.Select(name) {
		_ = c.Remove(node)
	}
}

func (c *Component) Children() []Node {
	return c.children.all()
}

func (c *Component) Components() []*Component {
	components := []*Component{}
	for _, node := range c.children.all() {
		if component, ok := node.(*Component); ok {
			components = append(components, component)
		}
	}

	return components
}

func (c *Component) Select(selector string) []Node {
	group, name := splitSelector(ascii.Upper(selector))
	if name == "" {
		return c.selectByGroup(group)
	}

	matches := c.children.named(name)
	if group == nil {
		return matches
	}

	return filterByGroup(matches, *group)
}

func splitSelector(selector string) (*string, string) {
	if !strings.Contains(selector, groupSeparator) {
		return nil, selector
	}

	group, name, _ := strings.Cut(selector, groupSeparator)

	return &group, name
}

func (c *Component) selectByGroup(group *string) []Node {
	return filterByGroup(c.children.all(), *group)
}

func filterByGroup(nodes []Node, group string) []Node {
	matches := []Node{}
	for _, node := range nodes {
		if property, ok := node.(*Property); ok && ascii.Upper(property.group) == group {
			matches = append(matches, property)
		}
	}

	return matches
}

func (c *Component) First(selector string) Node {
	matches := c.Select(selector)
	if len(matches) == 0 {
		return nil
	}

	return matches[0]
}

func (c *Component) FirstProperty(selector string) *Property {
	property, _ := c.First(selector).(*Property)

	return property
}

func (c *Component) Has(selector string) bool {
	return len(c.Select(selector)) > 0
}

func (c *Component) Serialize() string {
	var builder strings.Builder
	builder.WriteString(beginPrefix + c.name + lineBreak)
	for _, child := range c.SortedChildren() {
		builder.WriteString(child.Serialize())
	}

	builder.WriteString(endPrefix + c.name + lineBreak)

	return builder.String()
}

func (c *Component) SortedChildren() []Node {
	return sortedForSerialization(c.children.all())
}

func (c *Component) Root() *Document {
	return c.root
}
