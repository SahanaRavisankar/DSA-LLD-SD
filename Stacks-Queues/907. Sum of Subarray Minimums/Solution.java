class Solution {
    public int sumSubarrayMins(int[] nums) {
        int[] nsl = findNsl(nums);
        int[] nsr = findNsr(nums);
        long res = 0;
        int n = nums.length;
        long mod = 1_000_000_007;

        for (int i = 0; i < n; i++) {
            long left = (long)nsr[i] - i;
            long right = (long)i - nsl[i];
            res += ((left * right) % mod * nums[i]) % mod;
        }

        return (int) (res % mod);
    }

    int[] findNsl(int[] nums) {
        int n = nums.length;
        int[] nsl = new int[n];
        Stack<Integer> stack = new Stack<>();

        for (int i = 0; i < n; i++) {
            while (!stack.isEmpty() && nums[stack.peek()] >= nums[i]) {
                stack.pop();
            }

            if (!stack.isEmpty()) {
                nsl[i] = stack.peek();
            } else {
                nsl[i] = -1;
            }

            stack.add(i);
        }

        return nsl;
    }
    

    int[] findNsr(int[] nums) {
        int n = nums.length;
        int[] nsr = new int[n];
        Stack<Integer> stack = new Stack<>();

        for (int i = n - 1; i >= 0; i--) {
            while (!stack.isEmpty() && nums[stack.peek()] > nums[i]) {
                stack.pop();
            }

            if (!stack.isEmpty()) {
                nsr[i] = stack.peek();
            } else {
                nsr[i] = n;
            }

            stack.add(i);
        }

        return nsr;
    }
}
