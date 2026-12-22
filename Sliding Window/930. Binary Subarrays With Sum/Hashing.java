class Solution {
    public int numSubarraysWithSum(int[] nums, int goal) {
        int n = nums.length;
        int[] prefix = new int[n];
        prefix[0] = nums[0];
        int res = 0;

        for (int i = 1; i < n; i++) {
            prefix[i] = prefix[i - 1] + nums[i];
        }

        Map<Integer, Integer> map = new HashMap<>();
        map.put(0, 1);

        for (int num : prefix) {
            if (map.containsKey(num - goal)) {
                res += map.get(num - goal);
            }
            map.put(num, map.getOrDefault(num, 0) + 1);
        }

        return res;
    }
}
