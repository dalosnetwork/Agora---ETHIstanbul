// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {Types} from "../libraries/Types.sol";

/// @title IAssetHolder
/// @notice Interface for ERC-7824 Asset Holder contract
interface IAssetHolder {
    /// @notice Deposit assets into a channel
    /// @param channelId The channel identifier
    /// @param expectedHeld Amount expected to be held
    /// @param amount Amount to deposit
    function deposit(bytes32 channelId, uint256 expectedHeld, uint256 amount) external payable;
    
    /// @notice Transfer assets between channels
    /// @param fromChannelId Source channel ID
    /// @param toChannelId Destination channel ID  
    /// @param amount Amount to transfer
    function transfer(bytes32 fromChannelId, bytes32 toChannelId, uint256 amount) external;
    
    /// @notice Claim funds from a finalized channel
    /// @param channelId The channel identifier
    /// @param allocation Array of allocations
    /// @param proof Merkle proof for the allocation
    function claim(
        bytes32 channelId,
        Types.Allocation[] calldata allocation,
        bytes calldata proof
    ) external;
    
    /// @notice Set outcome for a channel
    /// @param channelId The channel identifier
    /// @param outcome Encoded outcome
    function setOutcome(bytes32 channelId, bytes calldata outcome) external;
    
    /// @notice Get holdings for a channel
    /// @param channelId The channel identifier
    /// @return Amount held for the channel
    function holdings(bytes32 channelId) external view returns (uint256);
    
    /// @notice Get outcome hash for a channel
    /// @param channelId The channel identifier
    /// @return Hash of the outcome
    function outcomeHashes(bytes32 channelId) external view returns (bytes32);
    
    /// @notice Check if an outcome is valid
    /// @param outcome The outcome to validate
    /// @return True if outcome is valid
    function validOutcome(bytes calldata outcome) external pure returns (bool);

    event Deposited(bytes32 indexed channelId, address indexed sender, uint256 amountDeposited, uint256 destinationHoldings);
    event AllocationUpdated(bytes32 indexed channelId, uint256 initialHoldings);
    event Reclaimed(bytes32 indexed channelId, address indexed receiver, uint256 amount);
}
