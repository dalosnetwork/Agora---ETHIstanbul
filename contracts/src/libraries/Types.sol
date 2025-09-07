// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

library Types {
    enum DealStatus {
        PENDING,
        FILLED,
        SETTLED,
        CANCELED,
        EXPIRED
    }

    enum Visibility {
        PUBLIC,
        PRIVATE
    }

    struct Deal {
        uint256 id;
        address maker;
        address baseToken;
        uint256 baseAmount;
        address quoteToken;
        uint256 quoteAmount;
        uint256 makerChainId;
        uint256 takerChainId;
        Visibility visibility;
        uint256 expiry;
        uint256 nonce;
        DealStatus status;
        address taker;
        uint256 createdAt;
        uint256 filledAt;
    }

    struct Settlement {
        uint256 dealId;
        address maker;
        address taker;
        uint256 baseAmount;
        uint256 quoteAmount;
        uint256 feeAmount;
        address feeVault;
        uint256 timestamp;
        bytes32 channelId;
        bytes proof;
    }

    struct ChannelState {
        bytes32 channelId;
        uint256 turnNum;
        bool isFinal;
        uint256 challengeDuration;
        bytes outcome;
        bytes appData;
        uint8 numParticipants;
        address[] participants;
    }

    // ERC-7824 State Channel Types
    struct Allocation {
        address destination;
        uint256 amount;
        uint8 allocationType;
        bytes metadata;
    }

    struct FixedPart {
        uint256 chainId;
        address[] participants;
        uint256 challengeDuration;
        address appDefinition;
        uint256 appData;
    }

    struct VariablePart {
        bytes outcome;
        bytes appData;
        uint256 turnNum;
        bool isFinal;
    }

    struct State {
        FixedPart fixedPart;
        VariablePart variablePart;
    }

    // Struct parameters to reduce stack pressure
    struct CreateDealParams {
        address baseToken;
        uint256 baseAmount;
        address quoteToken;
        uint256 quoteAmount;
        uint256 makerChainId;
        uint256 takerChainId;
        Visibility visibility;
        address[] whitelistedAddresses;
        uint256 expiry;
    }

    struct FinalizeSettlementParams {
        uint256 dealId;
        ChannelState channelState;
        bytes[] signatures;
    }
}
