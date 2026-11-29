package requests

import (
	. "github.com/boilerplate/src/union/find"
)

func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
	pRestrictions := make([][]bool, n)
	for i := 0; i < n; i++ {
		pRestrictions[i] = make([]bool, n)
	}
	for _, r := range restrictions {
		pRestrictions[r[0]][r[1]] = true
		pRestrictions[r[1]][r[0]] = true
	}
	parent := make([]int, n)
	members := make([][]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
		members[i] = append(members[i], i)
	}
	union := NewDsu(parent)
	out := make([]bool, len(requests))
loop:
	for i, r := range requests {
		u, v := r[0], r[1]
		pu, pv := union.Find(u), union.Find(v)
		if pu == pv {
			out[i] = true
		} else {
			for _, vMember := range members[pv] {
				if pRestrictions[pu][vMember] {
					continue loop
				}
			}
			for _, uMember := range members[pu] {
				if pRestrictions[pv][uMember] {
					continue loop
				}
			}
			union.Join(pv, pu)
			members[pu] = append(members[pu], members[pv]...)
			for r, exists := range pRestrictions[pv] {
				if !exists {
					continue
				}
				pRestrictions[pu][r] = true
			}
			out[i] = true
		}
	}
	return out
}
