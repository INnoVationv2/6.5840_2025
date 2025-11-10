package lock

import (
	"time"

	"6.5840/kvsrv1/rpc"
	"6.5840/kvtest1"
)

type Lock struct {
	ck       kvtest.IKVClerk
	lockName string
	hostName string
}

func MakeLock(ck kvtest.IKVClerk, l string) *Lock {
	lk := &Lock{ck: ck,
		lockName: l,
		hostName: kvtest.RandValue(8),
	}
	return lk
}

func (lk *Lock) Acquire() {
	for {
		val, version, ok := lk.ck.Get(lk.lockName)

		if ok == rpc.OK {
			if val == lk.hostName {
				return
			} else if val != lk.hostName {
				time.Sleep(time.Microsecond * 2000)
			}
		}

		if ok == rpc.ErrNoKey || val == "" {
			ok = lk.ck.Put(lk.lockName, lk.hostName, version)
			if ok == rpc.OK {
				return
			}
		}
	}
}

func (lk *Lock) Release() {
	for {
		val, version, ok := lk.ck.Get(lk.lockName)

		if ok == rpc.ErrNoKey || val == "" {
			return
		}

		if ok == rpc.OK && val == lk.hostName {
			ok = lk.ck.Put(lk.lockName, "", version)
			if ok == rpc.OK {
				return
			}
		}
	}
}
