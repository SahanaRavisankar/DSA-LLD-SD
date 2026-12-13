class Solution {
    public List<List<String>> partition(String s) {
        List<List<String>> res = new ArrayList<>();
        List<String> list = new ArrayList<>();
        solve(0, s, s.length(), res, list);
        return res;
    }

    private void solve(int idx, String s, int n, List<List<String>> res, List<String> list) {
        if (idx == n) {
            res.add(new ArrayList<>(list));
            return;
        }

        for (int i = idx; i < n; i++) {
            if (check(idx, i, s)) {
                list.add(s.substring(idx, i + 1));
                solve(i + 1, s, n, res, list);
                list.remove(list.size() - 1);
            }
        }
    }

    private boolean check(int i, int j, String s) {
        while (i < j) {
            if (s.charAt(i) != s.charAt(j)) {
                return false;
            }
            i++;
            j--;
        }
        return true;
    }
}
