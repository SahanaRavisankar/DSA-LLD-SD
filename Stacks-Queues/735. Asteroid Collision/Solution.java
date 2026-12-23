class Solution {
    public int[] asteroidCollision(int[] nums) {
        int n = nums.length;
        Stack<Integer> stack = new Stack<>();
        for (int i = 0; i < n; i++) {
            while (!stack.isEmpty() && nums[i] < 0 && stack.peek() > 0 && stack.peek() < (-1 * nums[i])) {
                stack.pop();
            }

            if (!stack.isEmpty() && stack.peek() > 0 && stack.peek() == -1 * nums[i]) {
                stack.pop();
            } else if (stack.isEmpty() || nums[i] > 0) {
                stack.add(nums[i]);
            } else if (!stack.isEmpty() && stack.peek() < 0 && nums[i] < 0) {
                stack.add(nums[i]);
            }
        }

        int k = stack.size() - 1;
        if (k == -1)
            return new int[]{};
        int[] res = new int[k+1];
        while (k >= 0) {
            res[k] = stack.pop();
            k--;
        }

        return res;
    }
}
