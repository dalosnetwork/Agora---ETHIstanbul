// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {Types} from "../libraries/Types.sol";

/// @title IAdjudicator
/// @notice Interface for ERC-7824 Adjudicator contract
interface IAdjudicator {
    /// @notice Challenge a state in a state channel
    /// @param fixedPart Fixed part of the state
    /// @param variablePart Variable part of the state
    /// @param signatures Participant signatures
    function challenge(
        Types.FixedPart calldata fixedPart,
        Types.VariablePart calldata variablePart,
        bytes[] calldata signatures
    ) external;
    
    /// @notice Respond to a challenge with a higher turn number state
    /// @param challengeState The state being challenged
    /// @param responseState The response state
    /// @param signatures Participant signatures for response
    function respond(
        Types.State calldata challengeState,
        Types.State calldata responseState,
        bytes[] calldata signatures
    ) external;
    
    /// @notice Checkpoint a finalized state
    /// @param fixedPart Fixed part of the state
    /// @param variablePart Variable part of the state
    /// @param signatures Participant signatures
    function checkpoint(
        Types.FixedPart calldata fixedPart,
        Types.VariablePart calldata variablePart,
        bytes[] calldata signatures
    ) external;
    
    /// @notice Get status of a channel
    /// @param channelId The channel identifier
    /// @return turnNumRecord Turn number record
    /// @return finalizesAt When the channel finalizes
    /// @return state Current state hash
    /// @return challengerAddress Address of challenger
    /// @return outcome Current outcome
    function getChannelStatus(bytes32 channelId) 
        external 
        view 
        returns (
            uint256 turnNumRecord,
            uint256 finalizesAt,
            bytes32 state,
            address challengerAddress,
            bytes memory outcome
        );
    
    /// @notice Check if signatures are valid for participants
    /// @param state The state being signed
    /// @param participants Array of participant addresses
    /// @param signatures Array of signatures
    /// @return True if all signatures are valid
    function validSignatures(
        bytes32 state,
        address[] calldata participants,
        bytes[] calldata signatures
    ) external pure returns (bool);

    event ChallengeRegistered(bytes32 indexed channelId, uint256 turnNumRecord, uint256 finalizesAt);
    event ChallengeCleared(bytes32 indexed channelId, uint256 newTurnNumRecord);
    event Concluded(bytes32 indexed channelId, uint256 finalizesAt);
}
