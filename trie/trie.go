// Prefix Tree (Trie) data structure
package trie

import "fmt"

const alphabetLen = 26 // a..z
const firstChar = 'a'

type TrieNode struct {
	children  []*TrieNode
	isWordEnd bool
	// count int
}

func NewTrieNode() *TrieNode {
	return &TrieNode{
		children:  make([]*TrieNode, alphabetLen),
		isWordEnd: false}
}

type Trie struct {
	root  *TrieNode
	count int
}

func New() *Trie {
	return &Trie{
		root:  NewTrieNode(),
		count: 0}
}

// time: O(|word|)
func (t *Trie) Add(word string) bool {
	node := t.root
	for i := range word {
		c := word[i] - firstChar
		if node.children[c] == nil {
			node.children[c] = NewTrieNode()
		}
		node = node.children[c]
	}
	if node.isWordEnd {
		return false
	}
	node.isWordEnd = true
	t.count++
	return true
}

// time: O(|word|), space: O(1)
func (t *Trie) FindNode(word string) *TrieNode {
	node := t.root
	for i, l := 0, len(word); i < l && node != nil; i++ {
		node = node.children[word[i]-firstChar]
	}
	return node
}

// time: O(|word|), space: O(1)
func (t *Trie) Exists(word string) bool {
	node := t.FindNode(word)
	return node != nil && node.isWordEnd
}

// time: O(|word|), space: O(1)
func (t *Trie) StartsWith(prefix string) bool {
	return t.FindNode(prefix) != nil
}

func (t *Trie) Remove(word string) bool {
	node := t.FindNode(word)
	exists := node != nil && node.isWordEnd
	if exists {
		node.isWordEnd = false // fake remove
		t.count--
	}
	return exists
}

func (t *Trie) Count() int { return t.count }

// ExistsSimilar searches for similar words with hamming distance at most maxHammingDist
func (t *Trie) ExistsSimilar(word string, maxHammingDist int) bool {
	wordLen := len(word)

	var exists func(node *TrieNode, pos int, hamDist int) bool
	exists = func(node *TrieNode, pos int, hamDist int) bool {
		if node == nil || hamDist > maxHammingDist {
			return false
		}
		if pos == wordLen {
			return node.isWordEnd
		}

		c := int(word[pos] - firstChar)
		for i, child := range node.children {
			if exists(child, pos+1, hamDist+btoi(i != c)) {
				return true
			}
		}
		return false
	}

	return exists(t.root, 0, 0)
}

// ExistsPattern checks patterns like "he.l.", where "." could be any letter
func (t *Trie) ExistsPattern(word string) bool {
	wordLen := len(word)

	var exists func(node *TrieNode, pos int) bool
	exists = func(node *TrieNode, pos int) bool {
		if node == nil {
			return false
		}
		if pos == wordLen {
			return node.isWordEnd
		}

		if word[pos] != '.' {
			return exists(node.children[word[pos]-firstChar], pos+1)
		}
		for _, child := range node.children {
			if exists(child, pos+1) {
				return true
			}
		}
		return false
	}

	return exists(t.root, 0)
}

// time: O(n), space: O(h)
func (t *Trie) GetWords() []string {
	words := []string{}

	var dfs func(node *TrieNode, prefix []byte)
	dfs = func(node *TrieNode, prefix []byte) {
		if node == nil {
			return
		}

		if node.isWordEnd {
			words = append(words, string(prefix))
		}
		for char, child := range node.children {
			dfs(child, append(prefix, byte(char)+firstChar))
		}
	}

	dfs(t.root, []byte{})
	return words
}

func (t Trie) String() string {
	words := t.GetWords()
	if len(words) == 0 {
		return "[]"
	}

	res := make([]byte, 1, len(words))
	res[0] = '['
	for _, word := range words {
		res = fmt.Appendf(res, "%v ", word)
	}
	res[len(res)-1] = ']'
	return string(res)
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
