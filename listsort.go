package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	P := l
	if P != nil {
		for P.Next != nil {
			prev := l
			for prev.Next != nil {
				if prev.Data > prev.Next.Data {
					prev.Data, prev.Next.Data = prev.Next.Data, prev.Data
				}
				prev = prev.Next
			}
			P = P.Next
		}
	}
	return l
}
