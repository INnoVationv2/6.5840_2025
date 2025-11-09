package kvsrv

import (
	"log"
	"sync"

	"6.5840/kvsrv1/rpc"
	"6.5840/labrpc"
	"6.5840/tester1"
)

const Debug = false

func DPrintf(format string, a ...interface{}) (n int, err error) {
	if Debug {
		log.Printf(format, a...)
	}
	return
}

type Pair struct {
	key     string
	value   string
	version rpc.Tversion
}

type KVServer struct {
	mu sync.RWMutex
	db map[string]*Pair
}

func MakeKVServer() *KVServer {
	return &KVServer{db: make(map[string]*Pair)}
}

// Get returns the value and version for args.Key, if args.Key
// exists. Otherwise, Get returns ErrNoKey.
func (kv *KVServer) Get(args *rpc.GetArgs, reply *rpc.GetReply) {
	kv.mu.RLock()
	defer kv.mu.RUnlock()

	pair, ok := kv.db[args.Key]
	if !ok {
		reply.Err = rpc.ErrNoKey
		return
	}

	reply.Err = rpc.OK
	reply.Value = pair.value
	reply.Version = pair.version
}

func (kv *KVServer) Put(args *rpc.PutArgs, reply *rpc.PutReply) {
	kv.mu.Lock()
	defer kv.mu.Unlock()

	pair, ok := kv.db[args.Key]

	if !ok {
		if args.Version != 0 {
			reply.Err = rpc.ErrNoKey
			return
		}
		kv.db[args.Key] = &Pair{
			key:     args.Key,
			value:   args.Value,
			version: 1,
		}
		reply.Err = rpc.OK
		return
	}

	if pair.version != args.Version {
		DPrintf("Put Failed(ErrVersion): Key:%v, Value:%v, Version:%v, dbVersion:%v ", args.Key, args.Value,
			args.Version, pair.version)
		reply.Err = rpc.ErrVersion
		return
	}

	pair.value = args.Value
	pair.version++
	reply.Err = rpc.OK
}

// You can ignore Kill() for this lab
func (kv *KVServer) Kill() {
}

// You can ignore all arguments; they are for replicated KVservers
func StartKVServer(ends []*labrpc.ClientEnd, gid tester.Tgid, srv int, persister *tester.Persister) []tester.IService {
	kv := MakeKVServer()
	return []tester.IService{kv}
}
