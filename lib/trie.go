package lib

import "strings"

type Trie struct {
	root *Node
}

type Node struct {
	children []*Node
	terminal bool
}

func Constructor() Trie {
	return Trie{
		root: newNode(),
	}
}

func newNode() *Node {
	return &Node{
		children: make([]*Node, 26),
	}
}

func (this *Trie) Insert(word string) {
	curr := this.root
	normalized := strings.ToLower(word)
	for _, ch := range normalized {
		idx := ch - 'a'
		if curr.children[idx] == nil {
			curr.children[idx] = newNode()
		}
		curr = curr.children[idx]
	}
	curr.terminal = true
}

func (this *Trie) navigate(word string) *Node {
	curr := this.root
	normalized := strings.ToLower(word)
	for _, ch := range normalized {
		idx := ch - 'a'
		if curr.children[idx] == nil {
			return nil
		}
		curr = curr.children[idx]
	}
	return curr
}

func (this *Trie) Search(word string) bool {
	node := this.navigate(word)
	return node != nil && node.terminal
}

func (this *Trie) StartsWith(prefix string) bool {
	node := this.navigate(prefix)
	return node != nil
}
