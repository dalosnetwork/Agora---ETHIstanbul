// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

library Errors {
    // Deal Creation Errors
    error InvalidBaseToken();
    error InvalidQuoteToken();
    error InvalidBaseAmount();
    error InvalidQuoteAmount();
    error InvalidExpiry();
    error InvalidChainId();
    error InvalidWhitelist();
    error SameChainTrade();
    error IdenticalTokens();

    // Deal Status Errors
    error DealNotFound();
    error DealNotPending();
    error DealExpired();
    error DealNotExpired();
    error DealAlreadyFilled();
    error DealAlreadyCanceled();
    error DealNotFilled();

    // Authorization Errors
    error NotMaker();
    error NotAuthorized();
    error NotWhitelisted();
    error InvalidTaker();

    // Transfer Errors
    error TransferFailed();
    error InsufficientBalance();
    error InsufficientAllowance();

    // Fee Errors
    error InvalidFeeBps();
    error InvalidFeeVault();
    error FeeCalculationError();

    // Channel Errors
    error InvalidChannelId();
    error ChannelNotOpen();
    error ChannelNotFinalized();
    error InvalidStateProof();
    error InvalidSignature();
    error ChallengeNotExpired();

    // Settlement Errors
    error SettlementFailed();
    error InvalidSettlementProof();
    error SettlementAlreadyProcessed();
    error CrossChainVerificationFailed();

    // Access Control Errors
    error OnlyOwner();
    error OnlyOperator();
    error ContractPaused();

    // General Errors
    error ZeroAddress();
    error InvalidNonce();
    error InvalidParticipantCount();
    error ReentrancyAttempt();
    error ArrayLengthMismatch();
}
