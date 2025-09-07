// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

library ExitFormat {
    enum AllocationType { simple, guarantee }
    
    struct SingleAssetExit {
        address asset;
        bytes assetMetadata;
        Allocation[] allocations;
    }
    
    struct AllocationItem {
        bytes32 destination;
        uint256 amount;
        uint8 allocationType;
        bytes metadata;
    }
    
    struct Allocation {
        bytes32 destination;
        uint256 amount;
        uint8 allocationType;
        bytes metadata;
    }
    
    struct GuaranteeMetadata {
        bytes32 left;
        bytes32 right;
    }
    
    function encodeExit(SingleAssetExit[] memory exits) internal pure returns (bytes memory) {
        return abi.encode(exits);
    }
    
    function decodeExit(bytes memory exitData) internal pure returns (SingleAssetExit[] memory) {
        return abi.decode(exitData, (SingleAssetExit[]));
    }
    
    function hashExit(SingleAssetExit[] memory exits) internal pure returns (bytes32) {
        return keccak256(encodeExit(exits));
    }
    
    // Helper function to convert address to bytes32
    function addressToBytes32(address addr) internal pure returns (bytes32) {
        return bytes32(uint256(uint160(addr)));
    }
    
    // Helper function to convert bytes32 to address
    function bytes32ToAddress(bytes32 b) internal pure returns (address) {
        return address(uint160(uint256(b)));
    }
}
