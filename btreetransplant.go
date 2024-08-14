package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if node.Parent.Right != nil && node.Parent.Right.Data == node.Data {
		node.Parent.Right = rplc
	} else if node.Parent.Left != nil {
		node.Parent.Left = rplc
	}
	return root
}
