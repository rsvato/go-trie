package lib

import "testing"

func TestTrie(t *testing.T) {
	trie := Constructor()
	trie.Insert("apple")
	sw := trie.StartsWith("app")
	if !sw {
		t.Errorf("Value 'app' should be true when searching for partial match, but is false")
	}
	found := trie.Search("apple")
	if !found {
		t.Errorf("Word 'apple' should return true when it put in trie, but is false")
	}
	found = trie.Search("app")
	if found {
		t.Errorf("Word 'app' should return false because it's partial match")
	}
	trie.Insert("app")
	found = trie.Search("app")
	if !found {
		t.Errorf("Word 'app' should return true because trie should be updated now")
	}
}
