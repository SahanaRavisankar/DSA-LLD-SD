class Solution {
    public int maxScore(int[] cardPoints, int k) {
        int max = 0;
        for (int i = 0; i <= k; i++) {
            int sum = 0;
            for (int j = 0; j < k - i; j++)
                sum += cardPoints[j];
            for (int j = cardPoints.length - 1; j >= cardPoints.length - i; j--)
                sum += cardPoints[j];
            max = Math.max(sum, max);
        }
        return max;
    }
}
