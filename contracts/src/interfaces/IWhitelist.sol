// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/// @title IWhitelist
/// @notice Interface for whitelist management
interface IWhitelist {
    /// @notice Check if an address is whitelisted for a specific deal
    /// @param dealId The deal identifier
    /// @param account The account to check
    /// @return True if the account is whitelisted
    function isWhitelisted(uint256 dealId, address account) external view returns (bool);
    
    /// @notice Add an address to a deal's whitelist
    /// @param dealId The deal identifier
    /// @param account The account to whitelist
    function addToWhitelist(uint256 dealId, address account) external;
    
    /// @notice Remove an address from a deal's whitelist
    /// @param dealId The deal identifier
    /// @param account The account to remove
    function removeFromWhitelist(uint256 dealId, address account) external;
    
    /// @notice Get all whitelisted addresses for a deal
    /// @param dealId The deal identifier
    /// @return Array of whitelisted addresses
    function getWhitelist(uint256 dealId) external view returns (address[] memory);
    
    /// @notice Set the entire whitelist for a deal
    /// @param dealId The deal identifier
    /// @param accounts Array of accounts to whitelist
    function setWhitelist(uint256 dealId, address[] calldata accounts) external;

    event AddedToWhitelist(uint256 indexed dealId, address indexed account);
    event RemovedFromWhitelist(uint256 indexed dealId, address indexed account);
    event WhitelistSet(uint256 indexed dealId, address[] accounts);
}
