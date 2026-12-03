package ordmap

import "container/list"

type keyVal[K comparable, V any] struct {
	key K
	val V
}

type OrdMap[K comparable, V any] struct {
	items *list.List
	links map[K]*list.Element
}

func New[K comparable, V any]() *OrdMap[K, V] {
	return &OrdMap[K, V]{
		items: list.New(),
		links: map[K]*list.Element{}}
}

func (om *OrdMap[K, V]) Size() int { return om.items.Len() }

func (om *OrdMap[K, V]) Put(key K, val V) bool { return om.PutBack(key, val) }

func (om *OrdMap[K, V]) Get(key K) (V, bool) {
	link, exists := om.links[key]
	if !exists {
		var dummy V
		return dummy, false
	}
	return link.Value.(keyVal[K, V]).val, true
}

func (om *OrdMap[K, V]) Remove(key K) bool {
	link, exists := om.links[key]
	if !exists {
		return false
	}
	om.items.Remove(link)
	om.links[key] = nil
	delete(om.links, key)
	return true
}

func (om *OrdMap[K, V]) Exists(key K) bool {
	_, exists := om.links[key]
	return exists
}

func (om *OrdMap[K, V]) PutBack(key K, val V) bool {
	link, exists := om.links[key]
	if exists {
		link.Value = keyVal[K, V]{key: key, val: val}
	} else {
		om.links[key] = om.items.PushBack(keyVal[K, V]{key: key, val: val})
	}
	return !exists
}

func (om *OrdMap[K, V]) PutFront(key K, val V) bool {
	link, exists := om.links[key]
	if exists {
		link.Value = keyVal[K, V]{key: key, val: val}
	} else {
		om.links[key] = om.items.PushFront(keyVal[K, V]{key: key, val: val})
	}
	return !exists
}

func (om *OrdMap[K, V]) Back() (key K, val V, exists bool) {
	if om.Size() == 0 {
		return key, val, false
	}
	kv := om.items.Back().Value.(keyVal[K, V])
	return kv.key, kv.val, true
}

func (om *OrdMap[K, V]) Front() (key K, val V, exists bool) {
	if om.Size() == 0 {
		return key, val, false
	}
	kv := om.items.Front().Value.(keyVal[K, V])
	return kv.key, kv.val, true
}

func (om *OrdMap[K, V]) InsertAfter(markKey, key K, val V) bool {
	mark, ok := om.links[markKey]
	if !ok {
		return false
	}
	if item, ok := om.links[key]; !ok {
		om.links[key] = om.items.InsertAfter(keyVal[K, V]{key, val}, mark)
	} else {
		om.items.MoveAfter(item, mark)
		item.Value = keyVal[K, V]{key: key, val: val}
	}
	return true
}

func (om *OrdMap[K, V]) InsertBefore(markKey, key K, val V) bool {
	mark, ok := om.links[markKey]
	if !ok {
		return false
	}
	if item, ok := om.links[key]; !ok {
		om.links[key] = om.items.InsertBefore(keyVal[K, V]{key, val}, mark)
	} else {
		om.items.MoveBefore(item, mark)
		item.Value = keyVal[K, V]{key: key, val: val}
	}
	return true
}

func (om *OrdMap[K, V]) GetIter() *Iter[K, V] { return om.GetIterFront() }

func (om *OrdMap[K, V]) GetIterFront() *Iter[K, V] {
	return &Iter[K, V]{item: om.items.Front()}
}

func (om *OrdMap[K, V]) GetIterBack() *Iter[K, V] {
	return &Iter[K, V]{item: om.items.Back()}
}

func (om *OrdMap[K, V]) GetIterAt(key K) *Iter[K, V] {
	link, ok := om.links[key]
	if !ok {
		return &Iter[K, V]{item: nil}
	}
	return &Iter[K, V]{item: link}
}
