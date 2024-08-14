package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if node.Parent.Right != nil && node.Parent.Right.Data == node.Data {
		n := node
		node.Parent.Right = rplc
		n.Parent = nil

	} else if node.Parent.Left != nil {
		n := node
		node.Parent.Left = rplc
		n.Parent = nil
	}
	return root
}
