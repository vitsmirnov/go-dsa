package ordmap

import "container/list"

type Iter[K comparable, V any] struct {
	item *list.Element
}

func (i *Iter[K, V]) Key() K { return i.item.Value.(keyVal[K, V]).key }

func (i *Iter[K, V]) Val() V { return i.item.Value.(keyVal[K, V]).val }

func (i *Iter[K, V]) KeyVal() (K, V) {
	kv := i.item.Value.(keyVal[K, V])
	return kv.key, kv.val
}

func (i *Iter[K, V]) End() bool { return i.item == nil }

func (i *Iter[K, V]) GoNext() bool {
	if i.item == nil {
		return false
	}
	i.item = i.item.Next()
	return true
}

func (i *Iter[K, V]) GoPrev() bool {
	if i.item == nil {
		return false
	}
	i.item = i.item.Prev()
	return true
}

func (i *Iter[K, V]) HasNext() bool {
	return i.item != nil && i.item.Next() != nil
}

func (i *Iter[K, V]) HasPrev() bool {
	return i.item != nil && i.item.Prev() != nil
}
