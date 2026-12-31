/**
 * Definition for a binary tree node.
 * public class TreeNode {
 *     int val;
 *     TreeNode left;
 *     TreeNode right;
 *     TreeNode() {}
 *     TreeNode(int val) { this.val = val; }
 *     TreeNode(int val, TreeNode left, TreeNode right) {
 *         this.val = val;
 *         this.left = left;
 *         this.right = right;
 *     }
 * }
 */
class Solution {
    public List<List<Integer>> levelOrder(TreeNode root) {
        List<List<Integer>> res = new ArrayList<>();
        
        getList(root, res, 0);

        return res;
    }

    void getList(TreeNode root, List<List<Integer>> res, int curr) {
        if (root == null) {
            return;
        }
        if (curr >= res.size()) {
            List<Integer> list = new ArrayList<>();
            list.add(root.val);
            res.add(list);
        } else {
            res.get(curr).add(root.val);
        }

        getList(root.left, res, curr + 1);
        getList(root.right, res, curr + 1);
    }
}
