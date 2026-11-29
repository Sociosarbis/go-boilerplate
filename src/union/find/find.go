package find

type Dsu struct {
	parent []int
}

func NewDsu(parent []int) Dsu {
	return Dsu{parent: parent}
}

func (self *Dsu) Find(x int) int {
	if self.parent[x] == x {
		return x
	}
	self.parent[x] = self.Find(self.parent[x])
	return self.parent[x]
}

func (self *Dsu) Join(x, y int) {
	px, py := self.Find(x), self.Find(y)
	if px != py {
		self.parent[px] = py
	}
}

func (self Dsu) Copy() Dsu {
	parent := make([]int, len(self.parent))
	copy(parent, self.parent)
	return NewDsu(parent)
}
