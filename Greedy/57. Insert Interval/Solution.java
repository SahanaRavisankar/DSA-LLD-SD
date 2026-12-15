class Solution {
    public int[][] insert(int[][] nums, int[] merge) {
        List<int[]> list = new ArrayList<>();
        int i = 0;
        int n = nums.length;
        if (n == 0) {
            return new int[][]{merge};
        }

        while (i < n && nums[i][1] < merge[0]) {
            list.add(nums[i]);
            i++;
        }

        int j = i;
        while (j < n && (nums[j][0] <= merge[1] || nums[j][1] < merge[1]))
            j++;
        int max = j - 1 >= 0 ? Math.max(nums[j - 1][1], merge[1]) : merge[1];
        int min = i < n ? Math.min(merge[0], nums[i][0]) : merge[0];
        list.add(new int[]{min, max});
        i = j;

        while (i < n) {
            list.add(nums[i]);
            i++;
        }

        int[][] res = new int[list.size()][2];
        return list.toArray(res);
    }
}