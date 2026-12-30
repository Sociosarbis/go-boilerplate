package distinct

func kthDistinct(arr []string, k int) string {
    distinct := make(map[string]bool, len(arr))
    for _, s := range arr {
    	_, ok := distinct[s]
    	distinct[s] = !ok
    }
    for _, s := range arr {
    	if yes, ok := distinct[s]; ok && yes {
    		k--
    		if k == 0 {
    			return s
    		}
    	}
    }
    return ""
}