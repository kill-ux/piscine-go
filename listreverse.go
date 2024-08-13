package piscine

func ListReverse(l *List) {
	var prev *NodeL
	var next *NodeL
	cur := l.Head
	l.Tail = l.Head
	for cur != nil {
		next, cur.Next, prev, cur = cur.Next, prev, cur, next
	}
	l.Head = prev
}
