package main

import (
	"fmt"

	"github.com/vitsmirnov/go-dsa/trie"
)

func main() {
	words := []string{"xy", "app", "apple", "beer", "add", "jam", "rental"}
	trie := trie.New()
	for _, word := range words {
		trie.Add(word)
	}
	fmt.Printf("Words (%v): %v\n", trie.Count(), trie)
	fmt.Println()
	word := "app"
	fmt.Printf("Word %q is in the trie: %v\n", word, trie.Exists(word))
	word = "ren"
	fmt.Printf("Word with prefix %q is in the trie: %v\n", word, trie.StartsWith(word))
	word = "xy"
	fmt.Printf("Word with prefix %q is in the trie: %v\n", word, trie.StartsWith(word))
	word = "xyz"
	fmt.Printf("Word with prefix %q is in the trie: %v\n", word, trie.StartsWith(word))
	word = "bear"
	fmt.Printf("Word %q is in the trie: %v\n", word, trie.Exists(word))
	fmt.Printf("Word similar (<= 1 different char) to %q is in the trie: %v\n", word,
		trie.ExistsSimilar(word, 1))
	word = "be.r"
	fmt.Printf("Word pattern %q is in the trie: %v\n", word, trie.ExistsPattern(word))
}
