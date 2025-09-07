// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {Script, console} from "forge-std/Script.sol";
import {AgoraOTC} from "../src/AgoraOTC.sol";
import {OtcApp} from "../src/apps/OtcApp.sol";

contract DeployScript is Script {
    function run() public {
        uint256 deployerPrivateKey = vm.envUint("PRIVATE_KEY");
        address feeVault = vm.envAddress("FEE_VAULT");
        uint256 feeBps = vm.envUint("FEE_BPS");
        
        vm.startBroadcast(deployerPrivateKey);
        
        // Deploy OTC App
        OtcApp otcApp = new OtcApp();
        console.log("OtcApp deployed at:", address(otcApp));
        
        // Deploy Agora OTC
        AgoraOTC agoraOTC = new AgoraOTC(feeVault, feeBps);
        console.log("AgoraOTC deployed at:", address(agoraOTC));
        
        vm.stopBroadcast();
        
        // Log deployment info for backend configuration
        console.log("=== Deployment Summary ===");
        console.log("Network:", block.chainid);
        console.log("OtcApp:", address(otcApp));
        console.log("AgoraOTC:", address(agoraOTC));
        console.log("Fee Vault:", feeVault);
        console.log("Fee BPS:", feeBps);
        console.log("Owner:", agoraOTC.owner());
        
        // Verify deployment
        require(agoraOTC.feeVault() == feeVault, "Fee vault mismatch");
        require(agoraOTC.feeBps() == feeBps, "Fee BPS mismatch");
        require(!agoraOTC.paused(), "Contract should not be paused");
        
        console.log("Deployment verification passed!");
    }
}
