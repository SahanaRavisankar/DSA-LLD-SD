class Solution {
    public int candy(int[] nums) {
        int n = nums.length;
        int[] cnt = new int[n];
        Arrays.fill(cnt, 1);

        for (int i = 1; i < n; i++)
            if (nums[i] > nums[i - 1])
                cnt[i] = Math.max(cnt[i - 1] + 1, cnt[i]);

        for (int i = n - 2; i >= 0; i--)
            if (nums[i] > nums[i + 1])
                cnt[i] = Math.max(cnt[i + 1] + 1, cnt[i]);

        int res = 0;
        for (int i = 0; i < n; i++)
            res += cnt[i];

        return res;
    }
}
