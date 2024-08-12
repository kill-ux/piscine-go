package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushBack(l *List, data interface{}) {
	newI := &NodeL{Data: data}
	if l.Head == nil {
		l.Head = newI
	} else {
		l.Tail.Next = newI
	}
	l.Tail = newI
}
