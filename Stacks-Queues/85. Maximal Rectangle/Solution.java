class Solution {
    public int maximalRectangle(char[][] matrix) {
        int n = matrix.length;
        int m = matrix[0].length;
        int[] hist = new int[m];
        for (int i = 0; i < m; i++) {
            hist[i] = matrix[0][i] == '0' ? 0 : 1;

        }
        int max = largestRectangleArea(hist);
        for (int j = 1; j < n; j++) {
            for (int i = 0; i < m; i++) {
                hist[i] = matrix[j][i] == '0' ? 0 : hist[i]+1;
            }
            max = Math.max(max, largestRectangleArea(hist));
        }
        return max;
    }

    int largestRectangleArea(int[] nums) {
        int[] nsr = getnsr(nums);
        int[] nsl = getnsl(nums);
        int max = 0;
        int n = nums.length;
        for (int i = 0; i < n; i++) {
            int area = (nsr[i] - nsl[i] - 1) * nums[i];
            max = Math.max(max, area);
        }
        return max;
    }

    int[] getnsr(int[] nums) {
        Stack<Integer> stk = new Stack<>();
        int n = nums.length;
        int[] nsr = new int[n];
        for (int i = n - 1; i >= 0; i--) {
            while (!stk.isEmpty() && nums[stk.peek()] >= nums[i])
                stk.pop();
            if (stk.isEmpty())
                nsr[i] = n;
            else
                nsr[i] = stk.peek();
            stk.add(i);
        }
        return nsr;
    }

    int[] getnsl(int[] nums) {
        Stack<Integer> stk = new Stack<>();
        int n = nums.length;
        int[] nsl = new int[n];
        for (int i = 0; i < n; i++) {
            while (!stk.isEmpty() && nums[stk.peek()] >= nums[i])
                stk.pop();
            if (stk.isEmpty())
                nsl[i] = -1;
            else
                nsl[i] = stk.peek();
            stk.add(i);
        }
        return nsl;
    }
}
