package main

import "patterns/factory/factory1"

func main() {
	s := factory1.NewStore(factory1.MemoryStorage)
	f, _ := s.Open("file")

	_, _ = f.Write([]byte("data"))
	defer f.Close()
}
