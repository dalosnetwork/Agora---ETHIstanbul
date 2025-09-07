package contracts

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// ERC20 contract interface
type ERC20 struct {
	address  common.Address
	contract ERC20Contract
	client   bind.ContractBackend
}

// ERC20Contract interface
type ERC20Contract interface {
	BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error)
	Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error)
	Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error)
	Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error)
	TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error)
	Name(opts *bind.CallOpts) (string, error)
	Symbol(opts *bind.CallOpts) (string, error)
	Decimals(opts *bind.CallOpts) (uint8, error)
	TotalSupply(opts *bind.CallOpts) (*big.Int, error)
}

func NewERC20(address common.Address, client bind.ContractBackend) (*ERC20, error) {
	return &ERC20{
		address: address,
		client:  client,
	}, nil
}

func (e *ERC20) Address() common.Address {
	return e.address
}

// Mock implementations - will be replaced with actual contract bindings
func (e *ERC20) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	return big.NewInt(1000000), nil // 1M tokens
}

func (e *ERC20) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	return big.NewInt(0), nil
}

func (e *ERC20) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return &types.Transaction{}, nil
}

func (e *ERC20) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return &types.Transaction{}, nil
}

func (e *ERC20) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return &types.Transaction{}, nil
}

func (e *ERC20) Name(opts *bind.CallOpts) (string, error) {
	return "Test Token", nil
}

func (e *ERC20) Symbol(opts *bind.CallOpts) (string, error) {
	return "TEST", nil
}

func (e *ERC20) Decimals(opts *bind.CallOpts) (uint8, error) {
	return 18, nil
}

func (e *ERC20) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	return big.NewInt(1000000000), nil // 1B tokens
}

// Helper function to approve max allowance
func (e *ERC20) ApproveMax(ctx context.Context, opts *bind.TransactOpts, spender common.Address) (*types.Transaction, error) {
	maxInt := new(big.Int)
	maxInt.SetString("115792089237316195423570985008687907853269984665640564039457584007913129639935", 10) // 2^256 - 1

	return e.Approve(opts, spender, maxInt)
}
