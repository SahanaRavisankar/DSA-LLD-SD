class Solution {
    public int eraseOverlapIntervals(int[][] intervals) {
        Arrays.sort(intervals, (a, b) -> Integer.compare(a[0], b[0]));
        int end = Integer.MIN_VALUE;
        int count = 0;
        for (int[] nums : intervals) {
            if (end == Integer.MIN_VALUE) {
                end = nums[1];
            } else if (end <= nums[0]) {
                end = nums[1];
                continue;
            }
            else {
                end = Math.min(end, nums[1]);
                count++;
            }
        }
        return count;
    }
}