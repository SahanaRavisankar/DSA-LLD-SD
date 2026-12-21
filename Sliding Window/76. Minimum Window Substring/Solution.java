class Solution {
    public String minWindow(String s, String t) {
        Map<Character, Integer> map = new HashMap<>();
        int count = 0;
        for (char ch : t.toCharArray()) {
            count++;
            map.put(ch, map.getOrDefault(ch, 0) + 1);
        }

        int i = 0, j = 0, min = Integer.MAX_VALUE;
        String str = "";

        while (j < s.length()) {
            if (map.getOrDefault(s.charAt(j), 0) > 0)
                count--;
            map.put(s.charAt(j), map.getOrDefault(s.charAt(j), 0) - 1);

            while (count == 0 && i <= j && i < s.length()) {
                if (count == 0) {
                    if (min > j - i + 1) {
                        min = j + 1 - i;
                        str = s.substring(i, j + 1);
                    }
                }
                map.put(s.charAt(i), map.get(s.charAt(i)) + 1);
                if (map.get(s.charAt(i)) > 0)
                    count++;
                i++;
            }
            j++;
        }

        return str;
    }
}
