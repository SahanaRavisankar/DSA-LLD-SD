class Solution {
    public long subArrayRanges(int[] nums) {
        int[] nsl = findNsl(nums);
        int[] nsr = findNsr(nums);
        int[] ngl = findNgl(nums);
        int[] ngr = findNgr(nums);
        long res = 0;
        int n = nums.length;

        for (int i = 0; i < n; i++) {
            long low = ((long)i - nsl[i]) * ((long)nsr[i] - i);
            long high = ((long)i - ngl[i]) * ((long)ngr[i] - i);
            res += ((high - low) * nums[i]);
        }

        return res;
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

    int[] findNgl(int[] nums) {
        int n = nums.length;
        int[] nsl = new int[n];
        Stack<Integer> stack = new Stack<>();

        for (int i = 0; i < n; i++) {
            while (!stack.isEmpty() && nums[stack.peek()] <= nums[i]) {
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
    

    int[] findNgr(int[] nums) {
        int n = nums.length;
        int[] nsr = new int[n];
        Stack<Integer> stack = new Stack<>();

        for (int i = n - 1; i >= 0; i--) {
            while (!stack.isEmpty() && nums[stack.peek()] < nums[i]) {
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
