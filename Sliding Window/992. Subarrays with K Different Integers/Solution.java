class Solution {
    public int subarraysWithKDistinct(int[] nums, int k) {
        return getMinKsubarr(nums, k) - getMinKsubarr(nums, k - 1);
    }

    int getMinKsubarr(int[] nums, int k) {
        if (k == 0) {
            return 0;
        }

        Map<Integer, Integer> map = new HashMap<>();
        int i = 0, j = 0, res = 0;
        int n = nums.length;

        while (j < n) {
            map.put(nums[j], map.getOrDefault(nums[j], 0) + 1);
            while (i < j && map.size() > k) {
                map.put(nums[i], map.get(nums[i]) - 1);
                if (map.get(nums[i]) == 0)
                    map.remove(nums[i]);
                i++;
            }
            if (map.size() <= k) {
                res += j - i + 1;
            }
            j++;
        }

        return res;
    }
}
