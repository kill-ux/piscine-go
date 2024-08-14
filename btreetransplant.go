package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if node.Parent.Right != nil && node.Parent.Right.Data == node.Data {
		node.Parent.Right = rplc
		rplc.Parent = node.Parent
		node.Parent = nil
	} else if node.Parent.Left != nil {
		node.Parent.Left = rplc
		rplc.Parent = node.Parent
		node.Parent = nil
	}
	return root
}
