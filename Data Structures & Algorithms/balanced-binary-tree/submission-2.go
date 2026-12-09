/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func checkHeight(node *TreeNode) int {
	if node == nil {
		return 0
	}

	left := checkHeight(node.Left)
	if left == -1 {
		return -1
	}

	right := checkHeight(node.Right)
	if right == -1 {
		return -1
	}

	diff := left - right
	if diff < -1 || diff > 1 {
		return -1
	}

	return max(left, right) + 1
}

func isBalanced(root *TreeNode) bool {
	return checkHeight(root) != -1
}
