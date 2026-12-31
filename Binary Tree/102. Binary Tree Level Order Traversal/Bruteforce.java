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
        int depth = getDepth(root);
        
        for (int i=1; i<= depth; i++) {
            List<Integer> list = new ArrayList<>();
            getList(root, list, i, 1);
            res.add(list);
        }

        return res;
    }

    int getDepth(TreeNode root) {
        if (root == null) {
            return 0;
        }

        int l = getDepth(root.left);
        int r = getDepth(root.right);

        return 1 + Math.max(l, r);
    }

    void getList(TreeNode root, List<Integer> list, int lvl, int curr) {
        if (root == null) {
            return;
        }
        if (curr == lvl) {
            list.add(root.val);
            return;
        }

        getList(root.left, list, lvl, curr + 1);
        getList(root.right, list, lvl, curr + 1);
    }
}
