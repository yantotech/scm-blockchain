package blockchain

import (
	"log"
	"math/big"
	"strconv"
	"strings"
	"scm-web/blockchain/bindings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// Client adalah wrapper untuk koneksi blockchain
type Client struct {
	EthClient *ethclient.Client
	Contract  *bindings.SCMContract
}

// GetTransactOpts membangun dan mengembalikan bind.TransactOpts yang siap digunakan untuk menandatangani transaksi write on-chain.
func (c *Client) GetTransactOpts(privateKeyHex string, chainIDStr string) (*bind.TransactOpts, error) {
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, err
	}

	chainIDInt, err := strconv.ParseInt(chainIDStr, 10, 64)
	if err != nil {
		chainIDInt = 11155111 // Default Sepolia jika gagal parsing
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, big.NewInt(chainIDInt))
	if err != nil {
		return nil, err
	}

	return auth, nil
}

// NewClient menginisialisasi koneksi ke node Ethereum/RPC
func NewClient(rpcURL string, contractAddressHex string) (*Client, error) {
	if rpcURL == "" {
		log.Println("Peringatan: RPC_URL kosong. Mode Blockchain dinonaktifkan sementara (Mock Mode).")
		// Jika RPC kosong, kita bisa mereturn client kosong agar server Web tetap bisa berjalan.
		return &Client{}, nil
	}

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, err
	}

	log.Printf("Berhasil terhubung ke Blockchain Node di %s\n", rpcURL)

	address := common.HexToAddress(contractAddressHex)
	contract, err := bindings.NewSCMContract(address, client)
	if err != nil {
		return nil, err
	}

	return &Client{
		EthClient: client,
		Contract:  contract,
	}, nil
}
