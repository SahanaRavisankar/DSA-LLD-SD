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
    getRoot(&res, root, 0)
    return res
}

func getRoot(list* [][]int, root *TreeNode, depth int) {
    if root == nil {
        return
    }

    if depth >= len(*list) {
        var add []int
        add = append(add, root.Val)
        *list = append(*list, add)
    } else {
        (*list)[depth] = append((*list)[depth], root.Val)
    }

    getRoot(list, root.Left, depth + 1)
    getRoot(list, root.Right, depth + 1)
}
