/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func levelOrder(root *TreeNode) [][]int {
    var res [][]int
    depth := getDepth(root)

    for i := 1; i <= depth; i++ {
        var list []int
        getRoot(&list, root, i, 1)
        res = append(res, list)
    }

    return res
}

func getRoot(list* []int, root *TreeNode, lvl, curr int) {
    if root == nil {
        return
    }

    if lvl == curr {
        *list = append(*list, root.Val)
        return
    }

    getRoot(list, root.Left, lvl, curr + 1)
    getRoot(list, root.Right, lvl, curr + 1)
}

func getDepth(root *TreeNode) int {
    if root == nil {
        return 0
    }

    l := getDepth(root.Left)
    r := getDepth(root.Right)

    return 1 + int(math.Max(float64(l), float64(r)))
}
