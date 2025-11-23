package trie

import (
	"database/sql"
)

type Trie struct {
	children map[rune]*Trie
	term     bool
}

type Product struct {
	Name string `json:"name"`
}

func (t *Trie) Add(s string) {
	cur := t
	for _, ch := range s {
		to, flag := cur.children[ch]
		if !flag {
			cur.children[ch] = &Trie{
				children: make(map[rune]*Trie),
				term:     false,
			}
			to = cur.children[ch]
		}
		cur = to
	}
	cur.term = true
}

func (t *Trie) Check(s string) bool {
	cur := t
	for _, ch := range s {
		to, flag := cur.children[ch]
		if !flag {
			return false
		}
		cur = to
	}
	return cur.term
}

func (t *Trie) getNode(s string) (*Trie, bool) {
	cur := t
	for _, ch := range s {
		to, flag := cur.children[ch]
		if !flag {
			return nil, false
		}
		cur = to
	}
	return cur, true
}

func walk(node *Trie, way string, list *[]string, limit int) {
	if node.term {
		*list = append(*list, way)
	}
	for ch, to := range node.children {
		if len(*list) == limit {
			return
		}
		walk(to, way+string(ch), list, limit)
	}
}

func (t *Trie) CommonPrefixList(s string, limit int) []string {
	node, flag := t.getNode(s)
	if !flag {
		return make([]string, 0)
	}
	list := make([]string, 0)
	walk(node, s, &list, limit)
	return list
}

func NewTrie(db *sql.DB) *Trie {
	trie := &Trie{children: make(map[rune]*Trie)}
	query := `SELECT name FROM products`
	rows, err := db.Query(query)
	if err != nil {
		return trie
	}
	defer rows.Close()
	var products []string
	for rows.Next() {
		var product string
		err := rows.Scan(&product)
		if err != nil {
			return trie
		}
		products = append(products, product)
	}

	for _, product := range products {
		trie.Add(product)
	}

	return trie
}

var DBSearch *Trie
