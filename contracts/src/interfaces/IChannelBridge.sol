// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {Types} from "../libraries/Types.sol";

/// @title IChannelBridge
/// @notice Interface for ERC-7824 state channel bridge integration
interface IChannelBridge {
    /// @notice Request settlement for a deal through state channel
    /// @param dealId The deal identifier
    /// @param proof Settlement proof from state channel
    function requestSettlement(uint256 dealId, bytes calldata proof) external;
    
    /// @notice Finalize settlement after channel consensus
    /// @param dealId The deal identifier
    /// @param channelState The final channel state
    /// @param signatures Array of participant signatures
    function finalizeSettlement(
        uint256 dealId, 
        Types.ChannelState calldata channelState,
        bytes[] calldata signatures
    ) external;
    
    /// @notice Challenge a settlement proposal
    /// @param dealId The deal identifier
    /// @param challengeState Alternative state with higher turn number
    /// @param proof Proof of the challenge state
    function challengeSettlement(
        uint256 dealId,
        Types.ChannelState calldata challengeState,
        bytes calldata proof
    ) external;
    
    /// @notice Respond to a challenge
    /// @param dealId The deal identifier
    /// @param responseState Higher turn number state
    /// @param proof Proof of the response state
    function respondToChallenge(
        uint256 dealId,
        Types.ChannelState calldata responseState,
        bytes calldata proof
    ) external;
    
    /// @notice Check if a channel state is valid
    /// @param channelState The channel state to validate
    /// @param signatures Participant signatures
    /// @return True if the state is valid
    function isValidState(
        Types.ChannelState calldata channelState,
        bytes[] calldata signatures
    ) external view returns (bool);
    
    /// @notice Get the current settlement status for a deal
    /// @param dealId The deal identifier
    /// @return status Current settlement status
    /// @return channelId Associated channel ID
    /// @return challengeDeadline Challenge deadline timestamp
    function getSettlementStatus(uint256 dealId) 
        external 
        view 
        returns (
            uint8 status,
            bytes32 channelId,
            uint256 challengeDeadline
        );

    event SettlementRequested(uint256 indexed dealId, bytes32 indexed channelId);
    event SettlementFinalized(uint256 indexed dealId, bytes32 indexed channelId);
    event SettlementChallenged(uint256 indexed dealId, bytes32 indexed channelId, address challenger);
    event ChallengeResponded(uint256 indexed dealId, bytes32 indexed channelId, address responder);
}
