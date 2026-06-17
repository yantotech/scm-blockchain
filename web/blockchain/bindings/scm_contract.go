// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bindings

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// SCMContractMetaData contains all meta data concerning the SCMContract contract.
var SCMContractMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"distributorId\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"newDeviceHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"DeviceBinding\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"distributorId\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"distributorAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"DistributorRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"productId\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"latitude\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"longitude\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"distributorId\",\"type\":\"string\"}],\"name\":\"LocationUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"producerAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"ProducerRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldProducer\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newProducer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"ProducerTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"productId\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"productName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"producerId\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"originLat\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"originLon\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"ProductRegistered\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"activeProducer\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"name\":\"distributorAddresses\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"name\":\"distributorDevices\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"distributorIds\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"distributorId\",\"type\":\"string\"}],\"name\":\"getDistributorDevice\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"productId\",\"type\":\"string\"}],\"name\":\"getProductBasicInfo\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"productName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"producerId\",\"type\":\"string\"},{\"internalType\":\"int256\",\"name\":\"originLat\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"originLon\",\"type\":\"int256\"},{\"internalType\":\"string\",\"name\":\"currentDistributorId\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"totalLocationRecords\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"productId\",\"type\":\"string\"}],\"name\":\"getProductHistory\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"productName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"producerId\",\"type\":\"string\"},{\"internalType\":\"int256\",\"name\":\"originLat\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"originLon\",\"type\":\"int256\"},{\"internalType\":\"string\",\"name\":\"currentDistributorId\",\"type\":\"string\"},{\"internalType\":\"int256[]\",\"name\":\"historyLats\",\"type\":\"int256[]\"},{\"internalType\":\"int256[]\",\"name\":\"historyLons\",\"type\":\"int256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"historyTimestamps\",\"type\":\"uint256[]\"},{\"internalType\":\"string[]\",\"name\":\"historyDistributors\",\"type\":\"string[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"getProductIdByIndex\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalProducts\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"producerList\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"productId\",\"type\":\"string\"}],\"name\":\"productExists\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"productIds\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"name\":\"products\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"productId\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"productName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"producerId\",\"type\":\"string\"},{\"internalType\":\"int256\",\"name\":\"originLat\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"originLon\",\"type\":\"int256\"},{\"internalType\":\"string\",\"name\":\"currentDistributorId\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"currentDeviceHash\",\"type\":\"bytes32\"},{\"internalType\":\"bool\",\"name\":\"exists\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"distributorId\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"distributorAddress\",\"type\":\"address\"}],\"name\":\"registerDistributor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"producerAddress\",\"type\":\"address\"}],\"name\":\"registerProducerAccount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"productId\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"productName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"producerId\",\"type\":\"string\"},{\"internalType\":\"int256\",\"name\":\"originLat\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"originLon\",\"type\":\"int256\"}],\"name\":\"registerProduct\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"registeredProducers\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newProducer\",\"type\":\"address\"}],\"name\":\"transferProducerRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"distributorId\",\"type\":\"string\"}],\"name\":\"transferProducerToDistributor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"distributorId\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"newDeviceHash\",\"type\":\"bytes32\"}],\"name\":\"updateDistributorDevice\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"productId\",\"type\":\"string\"},{\"internalType\":\"int256\",\"name\":\"latitude\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"longitude\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"distributorId\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"deviceHash\",\"type\":\"bytes32\"}],\"name\":\"updateLocation\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// SCMContractABI is the input ABI used to generate the binding from.
// Deprecated: Use SCMContractMetaData.ABI instead.
var SCMContractABI = SCMContractMetaData.ABI

// SCMContract is an auto generated Go binding around an Ethereum contract.
type SCMContract struct {
	SCMContractCaller     // Read-only binding to the contract
	SCMContractTransactor // Write-only binding to the contract
	SCMContractFilterer   // Log filterer for contract events
}

// SCMContractCaller is an auto generated read-only Go binding around an Ethereum contract.
type SCMContractCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SCMContractTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SCMContractTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SCMContractFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SCMContractFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SCMContractSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SCMContractSession struct {
	Contract     *SCMContract      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SCMContractCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SCMContractCallerSession struct {
	Contract *SCMContractCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// SCMContractTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SCMContractTransactorSession struct {
	Contract     *SCMContractTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// SCMContractRaw is an auto generated low-level Go binding around an Ethereum contract.
type SCMContractRaw struct {
	Contract *SCMContract // Generic contract binding to access the raw methods on
}

// SCMContractCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SCMContractCallerRaw struct {
	Contract *SCMContractCaller // Generic read-only contract binding to access the raw methods on
}

// SCMContractTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SCMContractTransactorRaw struct {
	Contract *SCMContractTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSCMContract creates a new instance of SCMContract, bound to a specific deployed contract.
func NewSCMContract(address common.Address, backend bind.ContractBackend) (*SCMContract, error) {
	contract, err := bindSCMContract(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SCMContract{SCMContractCaller: SCMContractCaller{contract: contract}, SCMContractTransactor: SCMContractTransactor{contract: contract}, SCMContractFilterer: SCMContractFilterer{contract: contract}}, nil
}

// NewSCMContractCaller creates a new read-only instance of SCMContract, bound to a specific deployed contract.
func NewSCMContractCaller(address common.Address, caller bind.ContractCaller) (*SCMContractCaller, error) {
	contract, err := bindSCMContract(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SCMContractCaller{contract: contract}, nil
}

// NewSCMContractTransactor creates a new write-only instance of SCMContract, bound to a specific deployed contract.
func NewSCMContractTransactor(address common.Address, transactor bind.ContractTransactor) (*SCMContractTransactor, error) {
	contract, err := bindSCMContract(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SCMContractTransactor{contract: contract}, nil
}

// NewSCMContractFilterer creates a new log filterer instance of SCMContract, bound to a specific deployed contract.
func NewSCMContractFilterer(address common.Address, filterer bind.ContractFilterer) (*SCMContractFilterer, error) {
	contract, err := bindSCMContract(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SCMContractFilterer{contract: contract}, nil
}

// bindSCMContract binds a generic wrapper to an already deployed contract.
func bindSCMContract(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SCMContractMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SCMContract *SCMContractRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SCMContract.Contract.SCMContractCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SCMContract *SCMContractRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SCMContract.Contract.SCMContractTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SCMContract *SCMContractRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SCMContract.Contract.SCMContractTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SCMContract *SCMContractCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SCMContract.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SCMContract *SCMContractTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SCMContract.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SCMContract *SCMContractTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SCMContract.Contract.contract.Transact(opts, method, params...)
}

// ActiveProducer is a free data retrieval call binding the contract method 0xcec6ffab.
//
// Solidity: function activeProducer() view returns(address)
func (_SCMContract *SCMContractCaller) ActiveProducer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "activeProducer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ActiveProducer is a free data retrieval call binding the contract method 0xcec6ffab.
//
// Solidity: function activeProducer() view returns(address)
func (_SCMContract *SCMContractSession) ActiveProducer() (common.Address, error) {
	return _SCMContract.Contract.ActiveProducer(&_SCMContract.CallOpts)
}

// ActiveProducer is a free data retrieval call binding the contract method 0xcec6ffab.
//
// Solidity: function activeProducer() view returns(address)
func (_SCMContract *SCMContractCallerSession) ActiveProducer() (common.Address, error) {
	return _SCMContract.Contract.ActiveProducer(&_SCMContract.CallOpts)
}

// DistributorAddresses is a free data retrieval call binding the contract method 0x76c1ab5e.
//
// Solidity: function distributorAddresses(string ) view returns(address)
func (_SCMContract *SCMContractCaller) DistributorAddresses(opts *bind.CallOpts, arg0 string) (common.Address, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "distributorAddresses", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DistributorAddresses is a free data retrieval call binding the contract method 0x76c1ab5e.
//
// Solidity: function distributorAddresses(string ) view returns(address)
func (_SCMContract *SCMContractSession) DistributorAddresses(arg0 string) (common.Address, error) {
	return _SCMContract.Contract.DistributorAddresses(&_SCMContract.CallOpts, arg0)
}

// DistributorAddresses is a free data retrieval call binding the contract method 0x76c1ab5e.
//
// Solidity: function distributorAddresses(string ) view returns(address)
func (_SCMContract *SCMContractCallerSession) DistributorAddresses(arg0 string) (common.Address, error) {
	return _SCMContract.Contract.DistributorAddresses(&_SCMContract.CallOpts, arg0)
}

// DistributorDevices is a free data retrieval call binding the contract method 0x3b8a840c.
//
// Solidity: function distributorDevices(string ) view returns(bytes32)
func (_SCMContract *SCMContractCaller) DistributorDevices(opts *bind.CallOpts, arg0 string) ([32]byte, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "distributorDevices", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DistributorDevices is a free data retrieval call binding the contract method 0x3b8a840c.
//
// Solidity: function distributorDevices(string ) view returns(bytes32)
func (_SCMContract *SCMContractSession) DistributorDevices(arg0 string) ([32]byte, error) {
	return _SCMContract.Contract.DistributorDevices(&_SCMContract.CallOpts, arg0)
}

// DistributorDevices is a free data retrieval call binding the contract method 0x3b8a840c.
//
// Solidity: function distributorDevices(string ) view returns(bytes32)
func (_SCMContract *SCMContractCallerSession) DistributorDevices(arg0 string) ([32]byte, error) {
	return _SCMContract.Contract.DistributorDevices(&_SCMContract.CallOpts, arg0)
}

// DistributorIds is a free data retrieval call binding the contract method 0x45d73d70.
//
// Solidity: function distributorIds(uint256 ) view returns(string)
func (_SCMContract *SCMContractCaller) DistributorIds(opts *bind.CallOpts, arg0 *big.Int) (string, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "distributorIds", arg0)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// DistributorIds is a free data retrieval call binding the contract method 0x45d73d70.
//
// Solidity: function distributorIds(uint256 ) view returns(string)
func (_SCMContract *SCMContractSession) DistributorIds(arg0 *big.Int) (string, error) {
	return _SCMContract.Contract.DistributorIds(&_SCMContract.CallOpts, arg0)
}

// DistributorIds is a free data retrieval call binding the contract method 0x45d73d70.
//
// Solidity: function distributorIds(uint256 ) view returns(string)
func (_SCMContract *SCMContractCallerSession) DistributorIds(arg0 *big.Int) (string, error) {
	return _SCMContract.Contract.DistributorIds(&_SCMContract.CallOpts, arg0)
}

// GetDistributorDevice is a free data retrieval call binding the contract method 0x7ba74e5d.
//
// Solidity: function getDistributorDevice(string distributorId) view returns(bytes32)
func (_SCMContract *SCMContractCaller) GetDistributorDevice(opts *bind.CallOpts, distributorId string) ([32]byte, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "getDistributorDevice", distributorId)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetDistributorDevice is a free data retrieval call binding the contract method 0x7ba74e5d.
//
// Solidity: function getDistributorDevice(string distributorId) view returns(bytes32)
func (_SCMContract *SCMContractSession) GetDistributorDevice(distributorId string) ([32]byte, error) {
	return _SCMContract.Contract.GetDistributorDevice(&_SCMContract.CallOpts, distributorId)
}

// GetDistributorDevice is a free data retrieval call binding the contract method 0x7ba74e5d.
//
// Solidity: function getDistributorDevice(string distributorId) view returns(bytes32)
func (_SCMContract *SCMContractCallerSession) GetDistributorDevice(distributorId string) ([32]byte, error) {
	return _SCMContract.Contract.GetDistributorDevice(&_SCMContract.CallOpts, distributorId)
}

// GetProductBasicInfo is a free data retrieval call binding the contract method 0x9119a343.
//
// Solidity: function getProductBasicInfo(string productId) view returns(string productName, string producerId, int256 originLat, int256 originLon, string currentDistributorId, uint256 totalLocationRecords)
func (_SCMContract *SCMContractCaller) GetProductBasicInfo(opts *bind.CallOpts, productId string) (struct {
	ProductName          string
	ProducerId           string
	OriginLat            *big.Int
	OriginLon            *big.Int
	CurrentDistributorId string
	TotalLocationRecords *big.Int
}, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "getProductBasicInfo", productId)

	outstruct := new(struct {
		ProductName          string
		ProducerId           string
		OriginLat            *big.Int
		OriginLon            *big.Int
		CurrentDistributorId string
		TotalLocationRecords *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ProductName = *abi.ConvertType(out[0], new(string)).(*string)
	outstruct.ProducerId = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.OriginLat = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.OriginLon = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.CurrentDistributorId = *abi.ConvertType(out[4], new(string)).(*string)
	outstruct.TotalLocationRecords = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetProductBasicInfo is a free data retrieval call binding the contract method 0x9119a343.
//
// Solidity: function getProductBasicInfo(string productId) view returns(string productName, string producerId, int256 originLat, int256 originLon, string currentDistributorId, uint256 totalLocationRecords)
func (_SCMContract *SCMContractSession) GetProductBasicInfo(productId string) (struct {
	ProductName          string
	ProducerId           string
	OriginLat            *big.Int
	OriginLon            *big.Int
	CurrentDistributorId string
	TotalLocationRecords *big.Int
}, error) {
	return _SCMContract.Contract.GetProductBasicInfo(&_SCMContract.CallOpts, productId)
}

// GetProductBasicInfo is a free data retrieval call binding the contract method 0x9119a343.
//
// Solidity: function getProductBasicInfo(string productId) view returns(string productName, string producerId, int256 originLat, int256 originLon, string currentDistributorId, uint256 totalLocationRecords)
func (_SCMContract *SCMContractCallerSession) GetProductBasicInfo(productId string) (struct {
	ProductName          string
	ProducerId           string
	OriginLat            *big.Int
	OriginLon            *big.Int
	CurrentDistributorId string
	TotalLocationRecords *big.Int
}, error) {
	return _SCMContract.Contract.GetProductBasicInfo(&_SCMContract.CallOpts, productId)
}

// GetProductHistory is a free data retrieval call binding the contract method 0xd4f50453.
//
// Solidity: function getProductHistory(string productId) view returns(string productName, string producerId, int256 originLat, int256 originLon, string currentDistributorId, int256[] historyLats, int256[] historyLons, uint256[] historyTimestamps, string[] historyDistributors)
func (_SCMContract *SCMContractCaller) GetProductHistory(opts *bind.CallOpts, productId string) (struct {
	ProductName          string
	ProducerId           string
	OriginLat            *big.Int
	OriginLon            *big.Int
	CurrentDistributorId string
	HistoryLats          []*big.Int
	HistoryLons          []*big.Int
	HistoryTimestamps    []*big.Int
	HistoryDistributors  []string
}, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "getProductHistory", productId)

	outstruct := new(struct {
		ProductName          string
		ProducerId           string
		OriginLat            *big.Int
		OriginLon            *big.Int
		CurrentDistributorId string
		HistoryLats          []*big.Int
		HistoryLons          []*big.Int
		HistoryTimestamps    []*big.Int
		HistoryDistributors  []string
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ProductName = *abi.ConvertType(out[0], new(string)).(*string)
	outstruct.ProducerId = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.OriginLat = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.OriginLon = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.CurrentDistributorId = *abi.ConvertType(out[4], new(string)).(*string)
	outstruct.HistoryLats = *abi.ConvertType(out[5], new([]*big.Int)).(*[]*big.Int)
	outstruct.HistoryLons = *abi.ConvertType(out[6], new([]*big.Int)).(*[]*big.Int)
	outstruct.HistoryTimestamps = *abi.ConvertType(out[7], new([]*big.Int)).(*[]*big.Int)
	outstruct.HistoryDistributors = *abi.ConvertType(out[8], new([]string)).(*[]string)

	return *outstruct, err

}

// GetProductHistory is a free data retrieval call binding the contract method 0xd4f50453.
//
// Solidity: function getProductHistory(string productId) view returns(string productName, string producerId, int256 originLat, int256 originLon, string currentDistributorId, int256[] historyLats, int256[] historyLons, uint256[] historyTimestamps, string[] historyDistributors)
func (_SCMContract *SCMContractSession) GetProductHistory(productId string) (struct {
	ProductName          string
	ProducerId           string
	OriginLat            *big.Int
	OriginLon            *big.Int
	CurrentDistributorId string
	HistoryLats          []*big.Int
	HistoryLons          []*big.Int
	HistoryTimestamps    []*big.Int
	HistoryDistributors  []string
}, error) {
	return _SCMContract.Contract.GetProductHistory(&_SCMContract.CallOpts, productId)
}

// GetProductHistory is a free data retrieval call binding the contract method 0xd4f50453.
//
// Solidity: function getProductHistory(string productId) view returns(string productName, string producerId, int256 originLat, int256 originLon, string currentDistributorId, int256[] historyLats, int256[] historyLons, uint256[] historyTimestamps, string[] historyDistributors)
func (_SCMContract *SCMContractCallerSession) GetProductHistory(productId string) (struct {
	ProductName          string
	ProducerId           string
	OriginLat            *big.Int
	OriginLon            *big.Int
	CurrentDistributorId string
	HistoryLats          []*big.Int
	HistoryLons          []*big.Int
	HistoryTimestamps    []*big.Int
	HistoryDistributors  []string
}, error) {
	return _SCMContract.Contract.GetProductHistory(&_SCMContract.CallOpts, productId)
}

// GetProductIdByIndex is a free data retrieval call binding the contract method 0x602c9745.
//
// Solidity: function getProductIdByIndex(uint256 index) view returns(string)
func (_SCMContract *SCMContractCaller) GetProductIdByIndex(opts *bind.CallOpts, index *big.Int) (string, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "getProductIdByIndex", index)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// GetProductIdByIndex is a free data retrieval call binding the contract method 0x602c9745.
//
// Solidity: function getProductIdByIndex(uint256 index) view returns(string)
func (_SCMContract *SCMContractSession) GetProductIdByIndex(index *big.Int) (string, error) {
	return _SCMContract.Contract.GetProductIdByIndex(&_SCMContract.CallOpts, index)
}

// GetProductIdByIndex is a free data retrieval call binding the contract method 0x602c9745.
//
// Solidity: function getProductIdByIndex(uint256 index) view returns(string)
func (_SCMContract *SCMContractCallerSession) GetProductIdByIndex(index *big.Int) (string, error) {
	return _SCMContract.Contract.GetProductIdByIndex(&_SCMContract.CallOpts, index)
}

// GetTotalProducts is a free data retrieval call binding the contract method 0x570aea8a.
//
// Solidity: function getTotalProducts() view returns(uint256)
func (_SCMContract *SCMContractCaller) GetTotalProducts(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "getTotalProducts")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalProducts is a free data retrieval call binding the contract method 0x570aea8a.
//
// Solidity: function getTotalProducts() view returns(uint256)
func (_SCMContract *SCMContractSession) GetTotalProducts() (*big.Int, error) {
	return _SCMContract.Contract.GetTotalProducts(&_SCMContract.CallOpts)
}

// GetTotalProducts is a free data retrieval call binding the contract method 0x570aea8a.
//
// Solidity: function getTotalProducts() view returns(uint256)
func (_SCMContract *SCMContractCallerSession) GetTotalProducts() (*big.Int, error) {
	return _SCMContract.Contract.GetTotalProducts(&_SCMContract.CallOpts)
}

// ProducerList is a free data retrieval call binding the contract method 0x207677de.
//
// Solidity: function producerList(uint256 ) view returns(address)
func (_SCMContract *SCMContractCaller) ProducerList(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "producerList", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ProducerList is a free data retrieval call binding the contract method 0x207677de.
//
// Solidity: function producerList(uint256 ) view returns(address)
func (_SCMContract *SCMContractSession) ProducerList(arg0 *big.Int) (common.Address, error) {
	return _SCMContract.Contract.ProducerList(&_SCMContract.CallOpts, arg0)
}

// ProducerList is a free data retrieval call binding the contract method 0x207677de.
//
// Solidity: function producerList(uint256 ) view returns(address)
func (_SCMContract *SCMContractCallerSession) ProducerList(arg0 *big.Int) (common.Address, error) {
	return _SCMContract.Contract.ProducerList(&_SCMContract.CallOpts, arg0)
}

// ProductExists is a free data retrieval call binding the contract method 0x8addc051.
//
// Solidity: function productExists(string productId) view returns(bool)
func (_SCMContract *SCMContractCaller) ProductExists(opts *bind.CallOpts, productId string) (bool, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "productExists", productId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ProductExists is a free data retrieval call binding the contract method 0x8addc051.
//
// Solidity: function productExists(string productId) view returns(bool)
func (_SCMContract *SCMContractSession) ProductExists(productId string) (bool, error) {
	return _SCMContract.Contract.ProductExists(&_SCMContract.CallOpts, productId)
}

// ProductExists is a free data retrieval call binding the contract method 0x8addc051.
//
// Solidity: function productExists(string productId) view returns(bool)
func (_SCMContract *SCMContractCallerSession) ProductExists(productId string) (bool, error) {
	return _SCMContract.Contract.ProductExists(&_SCMContract.CallOpts, productId)
}

// ProductIds is a free data retrieval call binding the contract method 0xcb51bba9.
//
// Solidity: function productIds(uint256 ) view returns(string)
func (_SCMContract *SCMContractCaller) ProductIds(opts *bind.CallOpts, arg0 *big.Int) (string, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "productIds", arg0)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// ProductIds is a free data retrieval call binding the contract method 0xcb51bba9.
//
// Solidity: function productIds(uint256 ) view returns(string)
func (_SCMContract *SCMContractSession) ProductIds(arg0 *big.Int) (string, error) {
	return _SCMContract.Contract.ProductIds(&_SCMContract.CallOpts, arg0)
}

// ProductIds is a free data retrieval call binding the contract method 0xcb51bba9.
//
// Solidity: function productIds(uint256 ) view returns(string)
func (_SCMContract *SCMContractCallerSession) ProductIds(arg0 *big.Int) (string, error) {
	return _SCMContract.Contract.ProductIds(&_SCMContract.CallOpts, arg0)
}

// Products is a free data retrieval call binding the contract method 0x0186a423.
//
// Solidity: function products(string ) view returns(string productId, string productName, string producerId, int256 originLat, int256 originLon, string currentDistributorId, bytes32 currentDeviceHash, bool exists)
func (_SCMContract *SCMContractCaller) Products(opts *bind.CallOpts, arg0 string) (struct {
	ProductId            string
	ProductName          string
	ProducerId           string
	OriginLat            *big.Int
	OriginLon            *big.Int
	CurrentDistributorId string
	CurrentDeviceHash    [32]byte
	Exists               bool
}, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "products", arg0)

	outstruct := new(struct {
		ProductId            string
		ProductName          string
		ProducerId           string
		OriginLat            *big.Int
		OriginLon            *big.Int
		CurrentDistributorId string
		CurrentDeviceHash    [32]byte
		Exists               bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ProductId = *abi.ConvertType(out[0], new(string)).(*string)
	outstruct.ProductName = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.ProducerId = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.OriginLat = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.OriginLon = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.CurrentDistributorId = *abi.ConvertType(out[5], new(string)).(*string)
	outstruct.CurrentDeviceHash = *abi.ConvertType(out[6], new([32]byte)).(*[32]byte)
	outstruct.Exists = *abi.ConvertType(out[7], new(bool)).(*bool)

	return *outstruct, err

}

// Products is a free data retrieval call binding the contract method 0x0186a423.
//
// Solidity: function products(string ) view returns(string productId, string productName, string producerId, int256 originLat, int256 originLon, string currentDistributorId, bytes32 currentDeviceHash, bool exists)
func (_SCMContract *SCMContractSession) Products(arg0 string) (struct {
	ProductId            string
	ProductName          string
	ProducerId           string
	OriginLat            *big.Int
	OriginLon            *big.Int
	CurrentDistributorId string
	CurrentDeviceHash    [32]byte
	Exists               bool
}, error) {
	return _SCMContract.Contract.Products(&_SCMContract.CallOpts, arg0)
}

// Products is a free data retrieval call binding the contract method 0x0186a423.
//
// Solidity: function products(string ) view returns(string productId, string productName, string producerId, int256 originLat, int256 originLon, string currentDistributorId, bytes32 currentDeviceHash, bool exists)
func (_SCMContract *SCMContractCallerSession) Products(arg0 string) (struct {
	ProductId            string
	ProductName          string
	ProducerId           string
	OriginLat            *big.Int
	OriginLon            *big.Int
	CurrentDistributorId string
	CurrentDeviceHash    [32]byte
	Exists               bool
}, error) {
	return _SCMContract.Contract.Products(&_SCMContract.CallOpts, arg0)
}

// RegisteredProducers is a free data retrieval call binding the contract method 0x76bc59ec.
//
// Solidity: function registeredProducers(address ) view returns(bool)
func (_SCMContract *SCMContractCaller) RegisteredProducers(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _SCMContract.contract.Call(opts, &out, "registeredProducers", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// RegisteredProducers is a free data retrieval call binding the contract method 0x76bc59ec.
//
// Solidity: function registeredProducers(address ) view returns(bool)
func (_SCMContract *SCMContractSession) RegisteredProducers(arg0 common.Address) (bool, error) {
	return _SCMContract.Contract.RegisteredProducers(&_SCMContract.CallOpts, arg0)
}

// RegisteredProducers is a free data retrieval call binding the contract method 0x76bc59ec.
//
// Solidity: function registeredProducers(address ) view returns(bool)
func (_SCMContract *SCMContractCallerSession) RegisteredProducers(arg0 common.Address) (bool, error) {
	return _SCMContract.Contract.RegisteredProducers(&_SCMContract.CallOpts, arg0)
}

// RegisterDistributor is a paid mutator transaction binding the contract method 0x84f56b1d.
//
// Solidity: function registerDistributor(string distributorId, address distributorAddress) returns()
func (_SCMContract *SCMContractTransactor) RegisterDistributor(opts *bind.TransactOpts, distributorId string, distributorAddress common.Address) (*types.Transaction, error) {
	return _SCMContract.contract.Transact(opts, "registerDistributor", distributorId, distributorAddress)
}

// RegisterDistributor is a paid mutator transaction binding the contract method 0x84f56b1d.
//
// Solidity: function registerDistributor(string distributorId, address distributorAddress) returns()
func (_SCMContract *SCMContractSession) RegisterDistributor(distributorId string, distributorAddress common.Address) (*types.Transaction, error) {
	return _SCMContract.Contract.RegisterDistributor(&_SCMContract.TransactOpts, distributorId, distributorAddress)
}

// RegisterDistributor is a paid mutator transaction binding the contract method 0x84f56b1d.
//
// Solidity: function registerDistributor(string distributorId, address distributorAddress) returns()
func (_SCMContract *SCMContractTransactorSession) RegisterDistributor(distributorId string, distributorAddress common.Address) (*types.Transaction, error) {
	return _SCMContract.Contract.RegisterDistributor(&_SCMContract.TransactOpts, distributorId, distributorAddress)
}

// RegisterProducerAccount is a paid mutator transaction binding the contract method 0x4195253a.
//
// Solidity: function registerProducerAccount(address producerAddress) returns()
func (_SCMContract *SCMContractTransactor) RegisterProducerAccount(opts *bind.TransactOpts, producerAddress common.Address) (*types.Transaction, error) {
	return _SCMContract.contract.Transact(opts, "registerProducerAccount", producerAddress)
}

// RegisterProducerAccount is a paid mutator transaction binding the contract method 0x4195253a.
//
// Solidity: function registerProducerAccount(address producerAddress) returns()
func (_SCMContract *SCMContractSession) RegisterProducerAccount(producerAddress common.Address) (*types.Transaction, error) {
	return _SCMContract.Contract.RegisterProducerAccount(&_SCMContract.TransactOpts, producerAddress)
}

// RegisterProducerAccount is a paid mutator transaction binding the contract method 0x4195253a.
//
// Solidity: function registerProducerAccount(address producerAddress) returns()
func (_SCMContract *SCMContractTransactorSession) RegisterProducerAccount(producerAddress common.Address) (*types.Transaction, error) {
	return _SCMContract.Contract.RegisterProducerAccount(&_SCMContract.TransactOpts, producerAddress)
}

// RegisterProduct is a paid mutator transaction binding the contract method 0x7cd043fd.
//
// Solidity: function registerProduct(string productId, string productName, string producerId, int256 originLat, int256 originLon) returns()
func (_SCMContract *SCMContractTransactor) RegisterProduct(opts *bind.TransactOpts, productId string, productName string, producerId string, originLat *big.Int, originLon *big.Int) (*types.Transaction, error) {
	return _SCMContract.contract.Transact(opts, "registerProduct", productId, productName, producerId, originLat, originLon)
}

// RegisterProduct is a paid mutator transaction binding the contract method 0x7cd043fd.
//
// Solidity: function registerProduct(string productId, string productName, string producerId, int256 originLat, int256 originLon) returns()
func (_SCMContract *SCMContractSession) RegisterProduct(productId string, productName string, producerId string, originLat *big.Int, originLon *big.Int) (*types.Transaction, error) {
	return _SCMContract.Contract.RegisterProduct(&_SCMContract.TransactOpts, productId, productName, producerId, originLat, originLon)
}

// RegisterProduct is a paid mutator transaction binding the contract method 0x7cd043fd.
//
// Solidity: function registerProduct(string productId, string productName, string producerId, int256 originLat, int256 originLon) returns()
func (_SCMContract *SCMContractTransactorSession) RegisterProduct(productId string, productName string, producerId string, originLat *big.Int, originLon *big.Int) (*types.Transaction, error) {
	return _SCMContract.Contract.RegisterProduct(&_SCMContract.TransactOpts, productId, productName, producerId, originLat, originLon)
}

// TransferProducerRole is a paid mutator transaction binding the contract method 0x1fcdd0d5.
//
// Solidity: function transferProducerRole(address newProducer) returns()
func (_SCMContract *SCMContractTransactor) TransferProducerRole(opts *bind.TransactOpts, newProducer common.Address) (*types.Transaction, error) {
	return _SCMContract.contract.Transact(opts, "transferProducerRole", newProducer)
}

// TransferProducerRole is a paid mutator transaction binding the contract method 0x1fcdd0d5.
//
// Solidity: function transferProducerRole(address newProducer) returns()
func (_SCMContract *SCMContractSession) TransferProducerRole(newProducer common.Address) (*types.Transaction, error) {
	return _SCMContract.Contract.TransferProducerRole(&_SCMContract.TransactOpts, newProducer)
}

// TransferProducerRole is a paid mutator transaction binding the contract method 0x1fcdd0d5.
//
// Solidity: function transferProducerRole(address newProducer) returns()
func (_SCMContract *SCMContractTransactorSession) TransferProducerRole(newProducer common.Address) (*types.Transaction, error) {
	return _SCMContract.Contract.TransferProducerRole(&_SCMContract.TransactOpts, newProducer)
}

// TransferProducerToDistributor is a paid mutator transaction binding the contract method 0xe4fb939d.
//
// Solidity: function transferProducerToDistributor(string distributorId) returns()
func (_SCMContract *SCMContractTransactor) TransferProducerToDistributor(opts *bind.TransactOpts, distributorId string) (*types.Transaction, error) {
	return _SCMContract.contract.Transact(opts, "transferProducerToDistributor", distributorId)
}

// TransferProducerToDistributor is a paid mutator transaction binding the contract method 0xe4fb939d.
//
// Solidity: function transferProducerToDistributor(string distributorId) returns()
func (_SCMContract *SCMContractSession) TransferProducerToDistributor(distributorId string) (*types.Transaction, error) {
	return _SCMContract.Contract.TransferProducerToDistributor(&_SCMContract.TransactOpts, distributorId)
}

// TransferProducerToDistributor is a paid mutator transaction binding the contract method 0xe4fb939d.
//
// Solidity: function transferProducerToDistributor(string distributorId) returns()
func (_SCMContract *SCMContractTransactorSession) TransferProducerToDistributor(distributorId string) (*types.Transaction, error) {
	return _SCMContract.Contract.TransferProducerToDistributor(&_SCMContract.TransactOpts, distributorId)
}

// UpdateDistributorDevice is a paid mutator transaction binding the contract method 0xf7c2cf3b.
//
// Solidity: function updateDistributorDevice(string distributorId, bytes32 newDeviceHash) returns()
func (_SCMContract *SCMContractTransactor) UpdateDistributorDevice(opts *bind.TransactOpts, distributorId string, newDeviceHash [32]byte) (*types.Transaction, error) {
	return _SCMContract.contract.Transact(opts, "updateDistributorDevice", distributorId, newDeviceHash)
}

// UpdateDistributorDevice is a paid mutator transaction binding the contract method 0xf7c2cf3b.
//
// Solidity: function updateDistributorDevice(string distributorId, bytes32 newDeviceHash) returns()
func (_SCMContract *SCMContractSession) UpdateDistributorDevice(distributorId string, newDeviceHash [32]byte) (*types.Transaction, error) {
	return _SCMContract.Contract.UpdateDistributorDevice(&_SCMContract.TransactOpts, distributorId, newDeviceHash)
}

// UpdateDistributorDevice is a paid mutator transaction binding the contract method 0xf7c2cf3b.
//
// Solidity: function updateDistributorDevice(string distributorId, bytes32 newDeviceHash) returns()
func (_SCMContract *SCMContractTransactorSession) UpdateDistributorDevice(distributorId string, newDeviceHash [32]byte) (*types.Transaction, error) {
	return _SCMContract.Contract.UpdateDistributorDevice(&_SCMContract.TransactOpts, distributorId, newDeviceHash)
}

// UpdateLocation is a paid mutator transaction binding the contract method 0x75e276c9.
//
// Solidity: function updateLocation(string productId, int256 latitude, int256 longitude, uint256 timestamp, string distributorId, bytes32 deviceHash) returns()
func (_SCMContract *SCMContractTransactor) UpdateLocation(opts *bind.TransactOpts, productId string, latitude *big.Int, longitude *big.Int, timestamp *big.Int, distributorId string, deviceHash [32]byte) (*types.Transaction, error) {
	return _SCMContract.contract.Transact(opts, "updateLocation", productId, latitude, longitude, timestamp, distributorId, deviceHash)
}

// UpdateLocation is a paid mutator transaction binding the contract method 0x75e276c9.
//
// Solidity: function updateLocation(string productId, int256 latitude, int256 longitude, uint256 timestamp, string distributorId, bytes32 deviceHash) returns()
func (_SCMContract *SCMContractSession) UpdateLocation(productId string, latitude *big.Int, longitude *big.Int, timestamp *big.Int, distributorId string, deviceHash [32]byte) (*types.Transaction, error) {
	return _SCMContract.Contract.UpdateLocation(&_SCMContract.TransactOpts, productId, latitude, longitude, timestamp, distributorId, deviceHash)
}

// UpdateLocation is a paid mutator transaction binding the contract method 0x75e276c9.
//
// Solidity: function updateLocation(string productId, int256 latitude, int256 longitude, uint256 timestamp, string distributorId, bytes32 deviceHash) returns()
func (_SCMContract *SCMContractTransactorSession) UpdateLocation(productId string, latitude *big.Int, longitude *big.Int, timestamp *big.Int, distributorId string, deviceHash [32]byte) (*types.Transaction, error) {
	return _SCMContract.Contract.UpdateLocation(&_SCMContract.TransactOpts, productId, latitude, longitude, timestamp, distributorId, deviceHash)
}

// SCMContractDeviceBindingIterator is returned from FilterDeviceBinding and is used to iterate over the raw logs and unpacked data for DeviceBinding events raised by the SCMContract contract.
type SCMContractDeviceBindingIterator struct {
	Event *SCMContractDeviceBinding // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SCMContractDeviceBindingIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SCMContractDeviceBinding)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SCMContractDeviceBinding)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SCMContractDeviceBindingIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SCMContractDeviceBindingIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SCMContractDeviceBinding represents a DeviceBinding event raised by the SCMContract contract.
type SCMContractDeviceBinding struct {
	DistributorId common.Hash
	NewDeviceHash [32]byte
	Timestamp     *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterDeviceBinding is a free log retrieval operation binding the contract event 0xed87e221f458fcbaad6552ac9fb90f1e11258d26d3d4730229407e5679e6151c.
//
// Solidity: event DeviceBinding(string indexed distributorId, bytes32 newDeviceHash, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) FilterDeviceBinding(opts *bind.FilterOpts, distributorId []string) (*SCMContractDeviceBindingIterator, error) {

	var distributorIdRule []interface{}
	for _, distributorIdItem := range distributorId {
		distributorIdRule = append(distributorIdRule, distributorIdItem)
	}

	logs, sub, err := _SCMContract.contract.FilterLogs(opts, "DeviceBinding", distributorIdRule)
	if err != nil {
		return nil, err
	}
	return &SCMContractDeviceBindingIterator{contract: _SCMContract.contract, event: "DeviceBinding", logs: logs, sub: sub}, nil
}

// WatchDeviceBinding is a free log subscription operation binding the contract event 0xed87e221f458fcbaad6552ac9fb90f1e11258d26d3d4730229407e5679e6151c.
//
// Solidity: event DeviceBinding(string indexed distributorId, bytes32 newDeviceHash, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) WatchDeviceBinding(opts *bind.WatchOpts, sink chan<- *SCMContractDeviceBinding, distributorId []string) (event.Subscription, error) {

	var distributorIdRule []interface{}
	for _, distributorIdItem := range distributorId {
		distributorIdRule = append(distributorIdRule, distributorIdItem)
	}

	logs, sub, err := _SCMContract.contract.WatchLogs(opts, "DeviceBinding", distributorIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SCMContractDeviceBinding)
				if err := _SCMContract.contract.UnpackLog(event, "DeviceBinding", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDeviceBinding is a log parse operation binding the contract event 0xed87e221f458fcbaad6552ac9fb90f1e11258d26d3d4730229407e5679e6151c.
//
// Solidity: event DeviceBinding(string indexed distributorId, bytes32 newDeviceHash, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) ParseDeviceBinding(log types.Log) (*SCMContractDeviceBinding, error) {
	event := new(SCMContractDeviceBinding)
	if err := _SCMContract.contract.UnpackLog(event, "DeviceBinding", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SCMContractDistributorRegisteredIterator is returned from FilterDistributorRegistered and is used to iterate over the raw logs and unpacked data for DistributorRegistered events raised by the SCMContract contract.
type SCMContractDistributorRegisteredIterator struct {
	Event *SCMContractDistributorRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SCMContractDistributorRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SCMContractDistributorRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SCMContractDistributorRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SCMContractDistributorRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SCMContractDistributorRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SCMContractDistributorRegistered represents a DistributorRegistered event raised by the SCMContract contract.
type SCMContractDistributorRegistered struct {
	DistributorId      common.Hash
	DistributorAddress common.Address
	Timestamp          *big.Int
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterDistributorRegistered is a free log retrieval operation binding the contract event 0x62a808ba6be6df74fa90ffb62fa69358980042fa9e308b60f9256e6189cb6c10.
//
// Solidity: event DistributorRegistered(string indexed distributorId, address indexed distributorAddress, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) FilterDistributorRegistered(opts *bind.FilterOpts, distributorId []string, distributorAddress []common.Address) (*SCMContractDistributorRegisteredIterator, error) {

	var distributorIdRule []interface{}
	for _, distributorIdItem := range distributorId {
		distributorIdRule = append(distributorIdRule, distributorIdItem)
	}
	var distributorAddressRule []interface{}
	for _, distributorAddressItem := range distributorAddress {
		distributorAddressRule = append(distributorAddressRule, distributorAddressItem)
	}

	logs, sub, err := _SCMContract.contract.FilterLogs(opts, "DistributorRegistered", distributorIdRule, distributorAddressRule)
	if err != nil {
		return nil, err
	}
	return &SCMContractDistributorRegisteredIterator{contract: _SCMContract.contract, event: "DistributorRegistered", logs: logs, sub: sub}, nil
}

// WatchDistributorRegistered is a free log subscription operation binding the contract event 0x62a808ba6be6df74fa90ffb62fa69358980042fa9e308b60f9256e6189cb6c10.
//
// Solidity: event DistributorRegistered(string indexed distributorId, address indexed distributorAddress, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) WatchDistributorRegistered(opts *bind.WatchOpts, sink chan<- *SCMContractDistributorRegistered, distributorId []string, distributorAddress []common.Address) (event.Subscription, error) {

	var distributorIdRule []interface{}
	for _, distributorIdItem := range distributorId {
		distributorIdRule = append(distributorIdRule, distributorIdItem)
	}
	var distributorAddressRule []interface{}
	for _, distributorAddressItem := range distributorAddress {
		distributorAddressRule = append(distributorAddressRule, distributorAddressItem)
	}

	logs, sub, err := _SCMContract.contract.WatchLogs(opts, "DistributorRegistered", distributorIdRule, distributorAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SCMContractDistributorRegistered)
				if err := _SCMContract.contract.UnpackLog(event, "DistributorRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDistributorRegistered is a log parse operation binding the contract event 0x62a808ba6be6df74fa90ffb62fa69358980042fa9e308b60f9256e6189cb6c10.
//
// Solidity: event DistributorRegistered(string indexed distributorId, address indexed distributorAddress, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) ParseDistributorRegistered(log types.Log) (*SCMContractDistributorRegistered, error) {
	event := new(SCMContractDistributorRegistered)
	if err := _SCMContract.contract.UnpackLog(event, "DistributorRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SCMContractLocationUpdatedIterator is returned from FilterLocationUpdated and is used to iterate over the raw logs and unpacked data for LocationUpdated events raised by the SCMContract contract.
type SCMContractLocationUpdatedIterator struct {
	Event *SCMContractLocationUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SCMContractLocationUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SCMContractLocationUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SCMContractLocationUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SCMContractLocationUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SCMContractLocationUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SCMContractLocationUpdated represents a LocationUpdated event raised by the SCMContract contract.
type SCMContractLocationUpdated struct {
	ProductId     common.Hash
	Latitude      *big.Int
	Longitude     *big.Int
	Timestamp     *big.Int
	DistributorId string
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterLocationUpdated is a free log retrieval operation binding the contract event 0x3c961ad5ff3a1e10ee5a166bce9c542e5e5ea3114ac26ef01cd569e28b853f47.
//
// Solidity: event LocationUpdated(string indexed productId, int256 latitude, int256 longitude, uint256 timestamp, string distributorId)
func (_SCMContract *SCMContractFilterer) FilterLocationUpdated(opts *bind.FilterOpts, productId []string) (*SCMContractLocationUpdatedIterator, error) {

	var productIdRule []interface{}
	for _, productIdItem := range productId {
		productIdRule = append(productIdRule, productIdItem)
	}

	logs, sub, err := _SCMContract.contract.FilterLogs(opts, "LocationUpdated", productIdRule)
	if err != nil {
		return nil, err
	}
	return &SCMContractLocationUpdatedIterator{contract: _SCMContract.contract, event: "LocationUpdated", logs: logs, sub: sub}, nil
}

// WatchLocationUpdated is a free log subscription operation binding the contract event 0x3c961ad5ff3a1e10ee5a166bce9c542e5e5ea3114ac26ef01cd569e28b853f47.
//
// Solidity: event LocationUpdated(string indexed productId, int256 latitude, int256 longitude, uint256 timestamp, string distributorId)
func (_SCMContract *SCMContractFilterer) WatchLocationUpdated(opts *bind.WatchOpts, sink chan<- *SCMContractLocationUpdated, productId []string) (event.Subscription, error) {

	var productIdRule []interface{}
	for _, productIdItem := range productId {
		productIdRule = append(productIdRule, productIdItem)
	}

	logs, sub, err := _SCMContract.contract.WatchLogs(opts, "LocationUpdated", productIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SCMContractLocationUpdated)
				if err := _SCMContract.contract.UnpackLog(event, "LocationUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseLocationUpdated is a log parse operation binding the contract event 0x3c961ad5ff3a1e10ee5a166bce9c542e5e5ea3114ac26ef01cd569e28b853f47.
//
// Solidity: event LocationUpdated(string indexed productId, int256 latitude, int256 longitude, uint256 timestamp, string distributorId)
func (_SCMContract *SCMContractFilterer) ParseLocationUpdated(log types.Log) (*SCMContractLocationUpdated, error) {
	event := new(SCMContractLocationUpdated)
	if err := _SCMContract.contract.UnpackLog(event, "LocationUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SCMContractProducerRegisteredIterator is returned from FilterProducerRegistered and is used to iterate over the raw logs and unpacked data for ProducerRegistered events raised by the SCMContract contract.
type SCMContractProducerRegisteredIterator struct {
	Event *SCMContractProducerRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SCMContractProducerRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SCMContractProducerRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SCMContractProducerRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SCMContractProducerRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SCMContractProducerRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SCMContractProducerRegistered represents a ProducerRegistered event raised by the SCMContract contract.
type SCMContractProducerRegistered struct {
	ProducerAddress common.Address
	Timestamp       *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterProducerRegistered is a free log retrieval operation binding the contract event 0x01b9a95fcbbe120cb15e5f0c136a06b0bf1eba7ebce479b06a3cadd28c50f846.
//
// Solidity: event ProducerRegistered(address indexed producerAddress, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) FilterProducerRegistered(opts *bind.FilterOpts, producerAddress []common.Address) (*SCMContractProducerRegisteredIterator, error) {

	var producerAddressRule []interface{}
	for _, producerAddressItem := range producerAddress {
		producerAddressRule = append(producerAddressRule, producerAddressItem)
	}

	logs, sub, err := _SCMContract.contract.FilterLogs(opts, "ProducerRegistered", producerAddressRule)
	if err != nil {
		return nil, err
	}
	return &SCMContractProducerRegisteredIterator{contract: _SCMContract.contract, event: "ProducerRegistered", logs: logs, sub: sub}, nil
}

// WatchProducerRegistered is a free log subscription operation binding the contract event 0x01b9a95fcbbe120cb15e5f0c136a06b0bf1eba7ebce479b06a3cadd28c50f846.
//
// Solidity: event ProducerRegistered(address indexed producerAddress, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) WatchProducerRegistered(opts *bind.WatchOpts, sink chan<- *SCMContractProducerRegistered, producerAddress []common.Address) (event.Subscription, error) {

	var producerAddressRule []interface{}
	for _, producerAddressItem := range producerAddress {
		producerAddressRule = append(producerAddressRule, producerAddressItem)
	}

	logs, sub, err := _SCMContract.contract.WatchLogs(opts, "ProducerRegistered", producerAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SCMContractProducerRegistered)
				if err := _SCMContract.contract.UnpackLog(event, "ProducerRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProducerRegistered is a log parse operation binding the contract event 0x01b9a95fcbbe120cb15e5f0c136a06b0bf1eba7ebce479b06a3cadd28c50f846.
//
// Solidity: event ProducerRegistered(address indexed producerAddress, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) ParseProducerRegistered(log types.Log) (*SCMContractProducerRegistered, error) {
	event := new(SCMContractProducerRegistered)
	if err := _SCMContract.contract.UnpackLog(event, "ProducerRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SCMContractProducerTransferredIterator is returned from FilterProducerTransferred and is used to iterate over the raw logs and unpacked data for ProducerTransferred events raised by the SCMContract contract.
type SCMContractProducerTransferredIterator struct {
	Event *SCMContractProducerTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SCMContractProducerTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SCMContractProducerTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SCMContractProducerTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SCMContractProducerTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SCMContractProducerTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SCMContractProducerTransferred represents a ProducerTransferred event raised by the SCMContract contract.
type SCMContractProducerTransferred struct {
	OldProducer common.Address
	NewProducer common.Address
	Timestamp   *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterProducerTransferred is a free log retrieval operation binding the contract event 0x9752fb3350d70da91f6bcafa4bcc3f35823c983307dfd05a26f2543fb107d52d.
//
// Solidity: event ProducerTransferred(address indexed oldProducer, address indexed newProducer, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) FilterProducerTransferred(opts *bind.FilterOpts, oldProducer []common.Address, newProducer []common.Address) (*SCMContractProducerTransferredIterator, error) {

	var oldProducerRule []interface{}
	for _, oldProducerItem := range oldProducer {
		oldProducerRule = append(oldProducerRule, oldProducerItem)
	}
	var newProducerRule []interface{}
	for _, newProducerItem := range newProducer {
		newProducerRule = append(newProducerRule, newProducerItem)
	}

	logs, sub, err := _SCMContract.contract.FilterLogs(opts, "ProducerTransferred", oldProducerRule, newProducerRule)
	if err != nil {
		return nil, err
	}
	return &SCMContractProducerTransferredIterator{contract: _SCMContract.contract, event: "ProducerTransferred", logs: logs, sub: sub}, nil
}

// WatchProducerTransferred is a free log subscription operation binding the contract event 0x9752fb3350d70da91f6bcafa4bcc3f35823c983307dfd05a26f2543fb107d52d.
//
// Solidity: event ProducerTransferred(address indexed oldProducer, address indexed newProducer, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) WatchProducerTransferred(opts *bind.WatchOpts, sink chan<- *SCMContractProducerTransferred, oldProducer []common.Address, newProducer []common.Address) (event.Subscription, error) {

	var oldProducerRule []interface{}
	for _, oldProducerItem := range oldProducer {
		oldProducerRule = append(oldProducerRule, oldProducerItem)
	}
	var newProducerRule []interface{}
	for _, newProducerItem := range newProducer {
		newProducerRule = append(newProducerRule, newProducerItem)
	}

	logs, sub, err := _SCMContract.contract.WatchLogs(opts, "ProducerTransferred", oldProducerRule, newProducerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SCMContractProducerTransferred)
				if err := _SCMContract.contract.UnpackLog(event, "ProducerTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProducerTransferred is a log parse operation binding the contract event 0x9752fb3350d70da91f6bcafa4bcc3f35823c983307dfd05a26f2543fb107d52d.
//
// Solidity: event ProducerTransferred(address indexed oldProducer, address indexed newProducer, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) ParseProducerTransferred(log types.Log) (*SCMContractProducerTransferred, error) {
	event := new(SCMContractProducerTransferred)
	if err := _SCMContract.contract.UnpackLog(event, "ProducerTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SCMContractProductRegisteredIterator is returned from FilterProductRegistered and is used to iterate over the raw logs and unpacked data for ProductRegistered events raised by the SCMContract contract.
type SCMContractProductRegisteredIterator struct {
	Event *SCMContractProductRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SCMContractProductRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SCMContractProductRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SCMContractProductRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SCMContractProductRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SCMContractProductRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SCMContractProductRegistered represents a ProductRegistered event raised by the SCMContract contract.
type SCMContractProductRegistered struct {
	ProductId   common.Hash
	ProductName string
	ProducerId  string
	OriginLat   *big.Int
	OriginLon   *big.Int
	Timestamp   *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterProductRegistered is a free log retrieval operation binding the contract event 0x65cd88fb10dc5bcb54bf0d7e70e57f17987c583802c3bdf3774ca2595709e2f2.
//
// Solidity: event ProductRegistered(string indexed productId, string productName, string producerId, int256 originLat, int256 originLon, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) FilterProductRegistered(opts *bind.FilterOpts, productId []string) (*SCMContractProductRegisteredIterator, error) {

	var productIdRule []interface{}
	for _, productIdItem := range productId {
		productIdRule = append(productIdRule, productIdItem)
	}

	logs, sub, err := _SCMContract.contract.FilterLogs(opts, "ProductRegistered", productIdRule)
	if err != nil {
		return nil, err
	}
	return &SCMContractProductRegisteredIterator{contract: _SCMContract.contract, event: "ProductRegistered", logs: logs, sub: sub}, nil
}

// WatchProductRegistered is a free log subscription operation binding the contract event 0x65cd88fb10dc5bcb54bf0d7e70e57f17987c583802c3bdf3774ca2595709e2f2.
//
// Solidity: event ProductRegistered(string indexed productId, string productName, string producerId, int256 originLat, int256 originLon, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) WatchProductRegistered(opts *bind.WatchOpts, sink chan<- *SCMContractProductRegistered, productId []string) (event.Subscription, error) {

	var productIdRule []interface{}
	for _, productIdItem := range productId {
		productIdRule = append(productIdRule, productIdItem)
	}

	logs, sub, err := _SCMContract.contract.WatchLogs(opts, "ProductRegistered", productIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SCMContractProductRegistered)
				if err := _SCMContract.contract.UnpackLog(event, "ProductRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProductRegistered is a log parse operation binding the contract event 0x65cd88fb10dc5bcb54bf0d7e70e57f17987c583802c3bdf3774ca2595709e2f2.
//
// Solidity: event ProductRegistered(string indexed productId, string productName, string producerId, int256 originLat, int256 originLon, uint256 timestamp)
func (_SCMContract *SCMContractFilterer) ParseProductRegistered(log types.Log) (*SCMContractProductRegistered, error) {
	event := new(SCMContractProductRegistered)
	if err := _SCMContract.contract.UnpackLog(event, "ProductRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
