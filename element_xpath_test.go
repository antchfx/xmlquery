package xmlquery

import (
	"strings"
	"testing"
)

func TestElementXPathRoundTrip(t *testing.T) {
	doc, err := Parse(strings.NewReader(`<?xml version="1.0"?>
<!-- before the root --><root xmlns="urn:root" xmlns:p="urn:other">
  <item id="a"/><!-- not an element --><?marker show?><p:item id="b"><item id="c"/></p:item>
  <item id="d"><item id="e"/><p:item id="f"/></item>
</root>`))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		selectExpr string
		want       string
	}{
		{"/*", "/*[1]"},
		{"//*[@id='a']", "/*[1]/*[1]"},
		{"//*[@id='b']", "/*[1]/*[3]"},
		{"//*[@id='c']", "/*[1]/*[3]/*[1]"},
		{"//*[@id='d']", "/*[1]/*[4]"},
		{"//*[@id='f']", "/*[1]/*[4]/*[2]"},
	}
	for _, tt := range tests {
		t.Run(tt.selectExpr, func(t *testing.T) {
			node := FindOne(doc, tt.selectExpr)
			if node == nil {
				t.Fatalf("fixture did not match %s", tt.selectExpr)
			}
			path := node.ElementXPath()
			if path != tt.want {
				t.Fatalf("ElementXPath() = %q, want %q", path, tt.want)
			}
			found, err := QueryAll(doc, path)
			if err != nil || len(found) != 1 || found[0] != node {
				t.Fatalf("QueryAll(%q) returned %v, %v; want only the original node", path, found, err)
			}
		})
	}
}

func TestElementXPathUnsupportedNodes(t *testing.T) {
	doc, err := Parse(strings.NewReader(`<root id="example">text<child/></root>`))
	if err != nil {
		t.Fatal(err)
	}
	detached := &Node{Type: ElementNode, Data: "detached"}
	nodes := []*Node{nil, detached, doc, FindOne(doc, "//@id"), FindOne(doc, "//text()")}
	for i, node := range nodes {
		if i >= 3 && node == nil {
			t.Fatalf("fixture node %d not found", i)
		}
		if got := node.ElementXPath(); got != "" {
			t.Errorf("node %d: ElementXPath() = %q, want empty string", i, got)
		}
	}
}

func TestElementXPathAfterTreeEdit(t *testing.T) {
	doc, err := Parse(strings.NewReader(`<root><item/><item/></root>`))
	if err != nil {
		t.Fatal(err)
	}
	first := FindOne(doc, "/root/item[1]")
	second := FindOne(doc, "/root/item[2]")
	if first == nil || second == nil || first == second {
		t.Fatal("fixture should have two distinct items")
	}
	before := second.ElementXPath()
	RemoveFromTree(first)
	after := second.ElementXPath()
	if before == after || FindOne(doc, after) != second {
		t.Fatalf("path after removal = %q, before = %q; want a new path to the remaining item", after, before)
	}
	if got := first.ElementXPath(); got != "" {
		t.Errorf("removed element has path %q", got)
	}
}
