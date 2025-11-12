package chain_transactionManager

// chain/chain_transactionManager/AddTransaction.go
import (
	"block_chain_Node/Node_service/Block_chain_service/block/transaction"
	"fmt"
)

func (tm *TransactionManager) AddTransaction(tx *transaction.Transaction) {
	select {
	case tm.TransChan <- tx:
	default:
		fmt.Println("交易通道满，丢弃交易:", tx.TxHash)
	}
}
