package piscine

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
