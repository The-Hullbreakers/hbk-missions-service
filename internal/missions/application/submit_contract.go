package application

import (
	"errors"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// SubmitContractHandler orchestrates the contract-submit use case: a roster
// member hands the contract over to reviewer adjudication.
type SubmitContractHandler struct {
	contracts ContractReader
	writer    ContractWriter
}

// NewSubmitContractHandler creates a handler with the required ports.
func NewSubmitContractHandler(contracts ContractReader, writer ContractWriter) *SubmitContractHandler {
	return &SubmitContractHandler{contracts: contracts, writer: writer}
}

// Handle transitions an IN_PROGRESS contract to PENDING_VALIDATION. The active
// slot frees immediately and the staged credits wait for reviewer
// adjudication — nothing reaches the ledger here.
func (h *SubmitContractHandler) Handle(identity domain.CallerIdentity, contractID string) error {
	contract, err := h.contracts.Get(contractID)
	if err != nil {
		return err
	}
	if err := contract.Submit(identity); err != nil {
		return err
	}
	if err := h.writer.Save(contract); err != nil {
		if errors.Is(err, domain.ErrContractWriteConflict) {
			return h.retryOnFreshContract(identity, contractID)
		}
		return recheckInProgress(h.contracts, contractID, err)
	}
	return nil
}

// retryOnFreshContract reloads the contract once after a fenced-write
// conflict and re-evaluates the submit transition — including the staged
// evidence bar — against current state, so a stale snapshot can never
// resurrect retracted media or skip the review requirements.
func (h *SubmitContractHandler) retryOnFreshContract(identity domain.CallerIdentity, contractID string) error {
	fresh, err := reloadContract(h.contracts, contractID)
	if err != nil {
		return err
	}
	if err := fresh.Submit(identity); err != nil {
		return err
	}
	if err := h.writer.Save(fresh); err != nil {
		return recheckInProgress(h.contracts, contractID, err)
	}
	return nil
}

// consistentContractReader is implemented by readers that can re-read a
// contract with strong consistency — the post-conflict recheck prefers it
// so a just-committed transition is never masked by an eventually-consistent
// read.
type consistentContractReader interface {
	GetConsistent(contractID string) (*domain.MissionContract, error)
}

// reloadContract reads the contract with strong consistency when the reader
// supports it, so a post-conflict retry never evaluates a stale snapshot.
func reloadContract(contracts ContractReader, contractID string) (*domain.MissionContract, error) {
	if reader, ok := contracts.(consistentContractReader); ok {
		return reader.GetConsistent(contractID)
	}
	return contracts.Get(contractID)
}

// recheckInProgress distinguishes a fenced-save conflict caused by the
// contract leaving IN_PROGRESS (a raced submit or lifecycle write) from an
// unrelated write failure: the stored state is re-read once — strongly when
// the reader supports it — and a state mismatch resolves
// ErrContractNotInProgress instead of the generic error. Shared by the
// in-progress write paths.
func recheckInProgress(contracts ContractReader, contractID string, writeErr error) error {
	stored, err := reloadContract(contracts, contractID)
	if err == nil && stored.State != domain.ContractInProgress {
		return domain.ErrContractNotInProgress
	}
	return writeErr
}
