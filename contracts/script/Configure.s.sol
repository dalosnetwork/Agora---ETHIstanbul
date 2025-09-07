// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {Script, console} from "forge-std/Script.sol";
import {AgoraOTC} from "../src/AgoraOTC.sol";

contract ConfigureScript is Script {
    function run() public {
        uint256 deployerPrivateKey = vm.envUint("PRIVATE_KEY");
        address agoraOTCAddress = vm.envAddress("AGORA_OTC_ADDRESS");
        
        vm.startBroadcast(deployerPrivateKey);
        
        AgoraOTC agoraOTC = AgoraOTC(agoraOTCAddress);
        
        // Update configuration if needed
        address newFeeVault = vm.envOr("NEW_FEE_VAULT", address(0));
        if (newFeeVault != address(0) && newFeeVault != agoraOTC.feeVault()) {
            console.log("Updating fee vault from", agoraOTC.feeVault(), "to", newFeeVault);
            agoraOTC.setFeeVault(newFeeVault);
        }
        
        uint256 newFeeBps = vm.envOr("NEW_FEE_BPS", uint256(0));
        if (newFeeBps != 0 && newFeeBps != agoraOTC.feeBps()) {
            console.log("Updating fee BPS from", agoraOTC.feeBps(), "to", newFeeBps);
            agoraOTC.setFeeBps(newFeeBps);
        }
        
        bool shouldPause = vm.envOr("PAUSE_CONTRACT", false);
        if (shouldPause != agoraOTC.paused()) {
            console.log("Setting pause state to", shouldPause);
            agoraOTC.setPaused(shouldPause);
        }
        
        vm.stopBroadcast();
        
        // Log current configuration
        console.log("=== Current Configuration ===");
        console.log("Contract:", address(agoraOTC));
        console.log("Owner:", agoraOTC.owner());
        console.log("Fee Vault:", agoraOTC.feeVault());
        console.log("Fee BPS:", agoraOTC.feeBps());
        console.log("Paused:", agoraOTC.paused());
        console.log("Deal Counter:", agoraOTC.dealCounter());
        
        console.log("Configuration complete!");
    }
}
