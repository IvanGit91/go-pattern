package factory1

import "io"

// Factory method creational design pattern allows creating objects without having to specify the exact type of the object that will be created.

type Store interface {
	Open(string) (io.ReadWriteCloser, error)
}

type StorageType int

const (
	DiskStorage StorageType = 1 << iota
	TempStorage
	MemoryStorage
)

func NewStore(t StorageType) Store {
	switch t {
	case MemoryStorage:
		return newMemoryStorage( /*...*/ )
	case DiskStorage:
		return newDiskStorage( /*...*/ )
	default:
		return newTempStorage( /*...*/ )
	}
}

func newTempStorage() Store {

	return nil
}

func newDiskStorage() Store {

	return nil
}

func newMemoryStorage() Store {

	return nil
}
