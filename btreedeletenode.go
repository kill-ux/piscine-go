package piscine

type TreeNode struct {
	Left, Right, Parent *TreeNode
	Data                string
}

func BTreeIsBinary(root *TreeNode) bool {
	if root == nil {
		return true
	}
	if root.Left != nil && root != nil && root.Left.Data >= root.Data {
		return false
	} else if root.Right != nil && root != nil && root.Data > root.Right.Data {
		return false
	} else {
		if !BTreeIsBinary(root.Left) {
			return false
		} else if !BTreeIsBinary(root.Right) {
			return false
		}
	}
	return true
}

func BTreeApplyInorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	BTreeApplyInorder(root.Left, f)
	f(root.Data)
	BTreeApplyInorder(root.Right, f)
}

func BTreeSearchItem(root *TreeNode, elem string) *TreeNode {
	curRoot := root
	for curRoot != nil {
		if elem == curRoot.Data {
			return curRoot
		}
		if curRoot.Left != nil && elem < curRoot.Data {
			curRoot = curRoot.Left
		} else if curRoot.Right != nil {
			curRoot = curRoot.Right
		} else {
			return nil
		}
	}
	return nil
}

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

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
	if root == nil {
		return &TreeNode{Data: data}
	}
	if data < root.Data {
		root.Left = BTreeInsertData(root.Left, data)
		root.Left.Parent = root

	} else {
		root.Right = BTreeInsertData(root.Right, data)
		root.Right.Parent = root
	}
	return root
}

func BTreeMin(root *TreeNode) *TreeNode {
	current := root
	for current != nil {
		if current.Left != nil {
			current = current.Left
		} else {
			return current
		}
	}
	return current
}

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
	var Left *TreeNode
	var rplc *TreeNode
	if root == node {
		if root.Right != nil {
			Left = root.Left
			root = root.Right
		} else {
			Left = root.Right
			root = root.Left
		}
		rplc = BTreeMin(root)
		node.Right = nil
		node.Left = nil
		node.Parent = nil

	} else {
		if node.Right != nil {
			if node.Left != nil {
				Left = node.Left
			}
			if node.Parent.Right == node {
				node.Parent.Right = node.Right
			} else {
				node.Parent.Left = node.Right
			}
			rplc = BTreeMin(node.Right)
			node.Right = nil
			node.Left = nil
			node.Parent = nil
		} else if node.Left != nil {
			if node.Parent.Left == node {
				node.Parent.Left = node.Left
			} else {
				node.Parent.Right = node.Left
			}
			node.Right = nil
			node.Left = nil
			node.Parent = nil
		} else {
			if node.Parent.Left == node {
				node.Parent.Left = nil
			} else {
				node.Parent.Right = nil
			}
			node.Parent = nil
		}
	}
	if rplc != nil && Left != nil {
		if rplc.Data > Left.Data {
			BTreeInsertData(rplc, string(rplc.Data[0]-1))
			BTreeTransplant(root, rplc.Left, Left)
		} else {
			BTreeInsertData(rplc, string(rplc.Data[0]+1))
			BTreeTransplant(root, rplc.Right, Left)
		}
	}

	return root
}
