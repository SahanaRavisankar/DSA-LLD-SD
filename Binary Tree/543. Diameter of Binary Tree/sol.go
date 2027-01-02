/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func diameterOfBinaryTree(root *TreeNode) int {
    max := -101
    explore(root, &max)
    return max
}

func explore(root *TreeNode, max* int) {
    if root == nil {
        return
    }

    l := getDepth(root.Left)
    r := getDepth(root.Right)
    *max = int(math.Max(float64(*max), float64(l+r)))

    explore(root.Left, max)
    explore(root.Right, max)
}

func getDepth(root *TreeNode) int {
    if root == nil {
        return 0
    }
    l := getDepth(root.Left);
    r := getDepth(root.Right);
    return 1 + int(math.Max(float64(l), float64(r)))
}
