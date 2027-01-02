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

    public int diameterOfBinaryTree(TreeNode root) {
        int[] max = new int[]{-101};
        explore(root, max);
        return max[0];
    }

    void explore(TreeNode root, int[] max) {
        if (root == null)
            return;
        int l = getDepth(root.left);
        int r = getDepth(root.right);
        max[0] = Math.max(max[0], l+r);

        explore(root.left, max);
        explore(root.right, max);
    }

    int getDepth(TreeNode root) {
        if (root == null)
            return 0;
        int l = getDepth(root.left);
        int r = getDepth(root.right);

        return Math.max(l, r)+ 1;
    }
}
