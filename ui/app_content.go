package ui

import (
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

// The list keeps only row identities and references to the current model.
// Controls, previews and card layouts are built on demand near the viewport.
type detailBlock struct {
	key    string
	secret vault.Effective
	item   *vault.Item
	title  string
	count  int
}

const (
	headerKey       = "header"
	destinationsKey = "destinations"
	emptyKey        = "empty"
)

func (v *appView) detailCount() int {
	v.secrets.blocked = false
	clear(v.blocks)
	v.blocks = v.blocks[:0]
	a := v.root.selected()
	if a == nil {
		return 0
	}
	effective := v.root.data.EffectiveSecrets(a)
	v.blocks = append(v.blocks, detailBlock{key: headerKey, count: len(effective)})
	for _, e := range effective {
		v.secrets.blocked = v.secrets.blocked || e.NeedsProfile(a)
		v.blocks = append(v.blocks, detailBlock{key: "secret/" + e.ID, secret: e})
	}
	v.blocks = append(v.blocks, detailBlock{key: destinationsKey})
	start := len(v.blocks)
	for _, s := range sections {
		items := a.ItemsOf(s.kinds...)
		for i, it := range items {
			block := detailBlock{key: "item/" + it.ID, item: it}
			if i == 0 {
				block.title, block.count = s.title, len(items)
			}
			v.blocks = append(v.blocks, block)
		}
	}
	if len(v.blocks) == start {
		v.blocks = append(v.blocks, detailBlock{key: emptyKey})
	}
	return len(v.blocks)
}

func (v *appView) detailKey(i int) any { return v.blocks[i].key }

func (v *appView) detailRow(i int) giode.Element {
	b := v.blocks[i]
	a := v.root.selected()
	var content giode.Element
	switch {
	case b.item != nil:
		card := v.root.rows.items.Get(b.item.ID, func() *itemCard { return newItemCard(v.root) })
		content = card.with(a, b.item)
	case b.secret.CISecret != nil:
		row := v.root.rows.secrets.Get(a.ID+"/"+b.secret.ID, func() *secretRow { return newSecretRow(v.root) })
		content = row.with(a, b.secret, v.secrets.blocked)
	}
	return v.block(a, b, content, i == 1, i == len(v.blocks)-1)
}
