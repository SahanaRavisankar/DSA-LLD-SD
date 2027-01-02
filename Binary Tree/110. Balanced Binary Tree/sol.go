/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func isBalanced(root *TreeNode) bool {
    if root == nil {
        return true
    }

    l := getDepth(root.Left)
    r := getDepth(root.Right)

    return int(math.Abs(float64(l-r))) <= 1 && isBalanced(root.Left) && isBalanced(root.Right)
}

func getDepth(root *TreeNode) int {
    if root == nil {
        return 0
    }
    l := getDepth(root.Left);
    r := getDepth(root.Right);
    return 1 + int(math.Max(float64(l), float64(r)))
}
