// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {Errors} from "./Errors.sol";

/// @title SafeTransferLib
/// @notice Safe ERC20 transfer library that handles non-standard ERC20 tokens
library SafeTransferLib {
    /// @notice Transfer tokens from one address to another
    /// @param token The token contract address
    /// @param from The sender address
    /// @param to The recipient address
    /// @param amount The amount to transfer
    function safeTransferFrom(address token, address from, address to, uint256 amount) internal {
        bool success;
        
        assembly {
            // Get a pointer to some free memory
            let freeMemoryPointer := mload(0x40)
            
            // Write the abi-encoded calldata into memory, beginning with the function selector
            mstore(freeMemoryPointer, 0x23b872dd00000000000000000000000000000000000000000000000000000000)
            mstore(add(freeMemoryPointer, 4), from) // Append the "from" argument
            mstore(add(freeMemoryPointer, 36), to) // Append the "to" argument
            mstore(add(freeMemoryPointer, 68), amount) // Append the "amount" argument
            
            success := and(
                // Set success to whether the call reverted, if not we check it either
                // returned exactly 1 (can't just be non-zero data), or had no return data
                or(and(eq(mload(0), 1), gt(returndatasize(), 31)), iszero(returndatasize())),
                // We use 100 because that's the total length of our calldata (4 + 32 * 3)
                // Counterintuitively, this call() must be positioned after the or() in the
                // surrounding and() because and() evaluates its arguments from right to left
                call(gas(), token, 0, freeMemoryPointer, 100, 0, 32)
            )
        }
        
        if (!success) revert Errors.TransferFailed();
    }
    
    /// @notice Transfer tokens to an address
    /// @param token The token contract address
    /// @param to The recipient address
    /// @param amount The amount to transfer
    function safeTransfer(address token, address to, uint256 amount) internal {
        bool success;
        
        assembly {
            // Get a pointer to some free memory
            let freeMemoryPointer := mload(0x40)
            
            // Write the abi-encoded calldata into memory, beginning with the function selector
            mstore(freeMemoryPointer, 0xa9059cbb00000000000000000000000000000000000000000000000000000000)
            mstore(add(freeMemoryPointer, 4), to) // Append the "to" argument
            mstore(add(freeMemoryPointer, 36), amount) // Append the "amount" argument
            
            success := and(
                // Set success to whether the call reverted, if not we check it either
                // returned exactly 1 (can't just be non-zero data), or had no return data
                or(and(eq(mload(0), 1), gt(returndatasize(), 31)), iszero(returndatasize())),
                // We use 68 because that's the total length of our calldata (4 + 32 * 2)
                call(gas(), token, 0, freeMemoryPointer, 68, 0, 32)
            )
        }
        
        if (!success) revert Errors.TransferFailed();
    }
    
    /// @notice Get the balance of an address
    /// @param token The token contract address
    /// @param account The account to check
    /// @return tokenBalance The token balance
    function balanceOf(address token, address account) internal view returns (uint256 tokenBalance) {
        assembly {
            // Get a pointer to some free memory
            let freeMemoryPointer := mload(0x40)
            
            // Write the abi-encoded calldata into memory, beginning with the function selector
            mstore(freeMemoryPointer, 0x70a0823100000000000000000000000000000000000000000000000000000000)
            mstore(add(freeMemoryPointer, 4), account) // Append the "account" argument
            
            // Call balanceOf and check if it succeeded
            if iszero(staticcall(gas(), token, freeMemoryPointer, 36, freeMemoryPointer, 32)) {
                revert(0, 0)
            }
            
            tokenBalance := mload(freeMemoryPointer)
        }
    }
}
