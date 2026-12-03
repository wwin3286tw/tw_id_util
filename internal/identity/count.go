package identity

// Count computes the number of distinct valid IDs matching a pattern without
// enumerating candidates. It tracks ten checksum remainders for each position.
// A malformed pattern returns an error; a valid format with a wrong checksum
// returns zero. The result is not the number of issued IDs or a security score.
func Count(pattern string) (uint64, error) {
	if err := validatePattern(pattern); err != nil {
		return 0, err
	}
	var dp [10]uint64
	dp[0] = 1
	for i := 0; i < 10; i++ {
		var next [10]uint64
		lo, hi := byte('0'), byte('9')
		if i == 0 {
			lo, hi = 'A', 'Z'
		} else if i == 1 {
			lo, hi = '1', '2'
		}
		if pattern[i] != '*' {
			lo, hi = pattern[i], pattern[i]
		}
		for c := lo; c <= hi; c++ {
			contribution := 0
			if i == 0 {
				v := locations[c-'A']
				contribution = v/10 + v%10*9
			} else {
				weight := 1
				if i < 9 {
					weight = 9 - i
				}
				contribution = int(c-'0') * weight
			}
			for remainder, n := range dp {
				next[(remainder+contribution)%10] += n
			}
		}
		dp = next
	}
	return dp[0], nil
}
