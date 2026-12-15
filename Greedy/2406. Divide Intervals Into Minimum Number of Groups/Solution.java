class Solution {
    public int minGroups(int[][] nums) {
        PriorityQueue<Integer> pq = new PriorityQueue<>();
        Arrays.sort(nums, (a, b) -> Integer.compare(a[0], b[0]));

        for (int[] num : nums) {
            if (!pq.isEmpty() && num[0] > pq.peek()) {
                pq.poll();
            }
            pq.add(num[1]);
        }

        return pq.size();
    }
}
