package lending

import (
	"errors"
	"sync"
)

type Address string

type Asset struct {
	Denom    string
	Decimals uint8
	Price    uint64
}

type Pool struct {
	Asset          string
	TotalDeposited uint64
	TotalBorrowed  uint64
	InterestRate   uint64
	LTV            uint64
}

type Position struct {
	Owner    Address
	Asset    string
	Deposited uint64
	Borrowed  uint64
}

type Keeper struct {
	mu        sync.RWMutex
	assets    map[string]*Asset
	pools     map[string]*Pool
	positions map[Address]map[string]*Position
}

func NewKeeper() *Keeper {
	return &Keeper{
		assets:    make(map[string]*Asset),
		pools:     make(map[string]*Pool),
		positions: make(map[Address]map[string]*Position),
	}
}

func (k *Keeper) RegisterAsset(denom string, decimals uint8, price uint64) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	if _, exists := k.assets[denom]; exists {
		return errors.New("asset already registered")
	}

	k.assets[denom] = &Asset{
		Denom:    denom,
		Decimals: decimals,
		Price:    price,
	}

	k.pools[denom] = &Pool{
		Asset:        denom,
		InterestRate: 500,
		LTV:          7500,
	}

	return nil
}

func (k *Keeper) Deposit(owner Address, denom string, amount uint64) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	pool, exists := k.pools[denom]
	if !exists {
		return errors.New("pool not found")
	}

	if k.positions[owner] == nil {
		k.positions[owner] = make(map[string]*Position)
	}

	pos, exists := k.positions[owner][denom]
	if !exists {
		pos = &Position{Owner: owner, Asset: denom}
		k.positions[owner][denom] = pos
	}

	pos.Deposited += amount
	pool.TotalDeposited += amount
	return nil
}

func (k *Keeper) Borrow(owner Address, denom string, amount uint64) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	pool, exists := k.pools[denom]
	if !exists {
		return errors.New("pool not found")
	}

	pos := k.positions[owner][denom]
	if pos == nil {
		return errors.New("no deposit found")
	}

	maxBorrow := (pos.Deposited * pool.LTV) / 10000
	if pos.Borrowed+amount > maxBorrow {
		return errors.New("exceeds LTV")
	}

	if pool.TotalDeposited-pool.TotalBorrowed < amount {
		return errors.New("insufficient liquidity")
	}

	pos.Borrowed += amount
	pool.TotalBorrowed += amount
	return nil
}

func (k *Keeper) Repay(owner Address, denom string, amount uint64) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	pool, exists := k.pools[denom]
	if !exists {
		return errors.New("pool not found")
	}

	pos := k.positions[owner][denom]
	if pos == nil || pos.Borrowed == 0 {
		return errors.New("no debt found")
	}

	if amount > pos.Borrowed {
		amount = pos.Borrowed
	}

	pos.Borrowed -= amount
	pool.TotalBorrowed -= amount
	return nil
}

func (k *Keeper) GetPosition(owner Address, denom string) (*Position, error) {
	k.mu.RLock()
	defer k.mu.RUnlock()

	if k.positions[owner] == nil || k.positions[owner][denom] == nil {
		return nil, errors.New("position not found")
	}
	return k.positions[owner][denom], nil
}

func (k *Keeper) GetPool(denom string) (*Pool, error) {
	k.mu.RLock()
	defer k.mu.RUnlock()

	pool, exists := k.pools[denom]
	if !exists {
		return nil, errors.New("pool not found")
	}
	return pool, nil
}
