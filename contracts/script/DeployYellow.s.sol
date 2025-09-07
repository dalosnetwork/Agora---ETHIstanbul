// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

import {Script} from "forge-std/Script.sol";
import {console} from "forge-std/console.sol";
import {YellowOTC} from "../src/YellowOTC.sol";
import {SimpleOTC} from "../src/SimpleOTC.sol";
import {NitroAdjudicator} from "../src/NitroAdjudicator.sol";
import {MultiAssetHolder} from "../src/MultiAssetHolder.sol";

contract DeployYellow is Script {
    function run() external {
        uint256 deployerPrivateKey = vm.envUint("PRIVATE_KEY");
        vm.startBroadcast(deployerPrivateKey);
        
        console.log("Deploying Yellow Network ERC-7824 contracts...");
        console.log("Deployer:", vm.addr(deployerPrivateKey));
        console.log("Chain ID:", block.chainid);
        
        // Deploy Nitro Adjudicator
        console.log("Deploying NitroAdjudicator...");
        NitroAdjudicator nitroAdjudicator = new NitroAdjudicator();
        console.log("NitroAdjudicator deployed at:", address(nitroAdjudicator));
        
        // Deploy Multi Asset Holder
        console.log("Deploying MultiAssetHolder...");
        MultiAssetHolder assetHolder = new MultiAssetHolder();
        console.log("MultiAssetHolder deployed at:", address(assetHolder));
        
        // Deploy Simple OTC (for basic functionality)
        console.log("Deploying SimpleOTC...");
        SimpleOTC simpleOTC = new SimpleOTC();
        console.log("SimpleOTC deployed at:", address(simpleOTC));
        
        // Deploy Yellow OTC (with ERC-7824 integration)
        console.log("Deploying YellowOTC...");
        YellowOTC yellowOTC = new YellowOTC(address(nitroAdjudicator));
        console.log("YellowOTC deployed at:", address(yellowOTC));
        
        console.log("=== Deployment Summary ===");
        console.log("NitroAdjudicator:", address(nitroAdjudicator));
        console.log("MultiAssetHolder:", address(assetHolder));
        console.log("SimpleOTC:", address(simpleOTC));
        console.log("YellowOTC:", address(yellowOTC));
        
        vm.stopBroadcast();
    }
}
