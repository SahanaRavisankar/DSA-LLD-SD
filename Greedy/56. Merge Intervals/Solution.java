class Solution {
    public int[][] merge(int[][] nums) {
        Arrays.sort(nums, (a, b) -> Integer.compare(a[0], b[0]));
        List<int[]> list = new ArrayList<>();
        int i = 0, j = 1, end = nums[0][1], n = nums.length;

        while (j < n) {
            while (j < n && end >= nums[j][0]){
                j++;
                end = Math.max(end, nums[j - 1][1]);
            }
            if (j < n && end < nums[j][0]) {
                list.add(new int[]{nums[i][0], end});
                i = j;
                j++;
                end = Math.max(end, nums[j - 1][1]);
            }
        }
        list.add(new int[]{nums[i][0], end});

        int[][] res = new int[list.size()][2];
        return list.toArray(res);
    }
}
