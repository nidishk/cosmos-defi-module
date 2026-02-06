package lending

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterAsset(t *testing.T) {
	k := NewKeeper()
	
	err := k.RegisterAsset("atom", 6, 1000)
	require.NoError(t, err)
	
	pool, err := k.GetPool("atom")
	require.NoError(t, err)
	assert.Equal(t, "atom", pool.Asset)
	assert.Equal(t, uint64(7500), pool.LTV)
}

func TestDeposit(t *testing.T) {
	k := NewKeeper()
	
	k.RegisterAsset("atom", 6, 1000)
	err := k.Deposit("user1", "atom", 1000)
	require.NoError(t, err)
	
	pos, err := k.GetPosition("user1", "atom")
	require.NoError(t, err)
	assert.Equal(t, uint64(1000), pos.Deposited)
	
	pool, _ := k.GetPool("atom")
	assert.Equal(t, uint64(1000), pool.TotalDeposited)
}

func TestBorrow(t *testing.T) {
	k := NewKeeper()
	
	k.RegisterAsset("atom", 6, 1000)
	k.Deposit("user1", "atom", 1000)
	
	err := k.Borrow("user1", "atom", 500)
	require.NoError(t, err)
	
	pos, _ := k.GetPosition("user1", "atom")
	assert.Equal(t, uint64(500), pos.Borrowed)
}

func TestBorrowExceedsLTV(t *testing.T) {
	k := NewKeeper()
	
	k.RegisterAsset("atom", 6, 1000)
	k.Deposit("user1", "atom", 1000)
	
	err := k.Borrow("user1", "atom", 800)
	assert.Error(t, err)
}

func TestRepay(t *testing.T) {
	k := NewKeeper()
	
	k.RegisterAsset("atom", 6, 1000)
	k.Deposit("user1", "atom", 1000)
	k.Borrow("user1", "atom", 500)
	
	err := k.Repay("user1", "atom", 200)
	require.NoError(t, err)
	
	pos, _ := k.GetPosition("user1", "atom")
	assert.Equal(t, uint64(300), pos.Borrowed)
}

func TestPoolLiquidity(t *testing.T) {
	k := NewKeeper()
	
	k.RegisterAsset("atom", 6, 1000)
	k.Deposit("user1", "atom", 1000)
	k.Deposit("user2", "atom", 500)
	
	pool, _ := k.GetPool("atom")
	assert.Equal(t, uint64(1500), pool.TotalDeposited)
}
