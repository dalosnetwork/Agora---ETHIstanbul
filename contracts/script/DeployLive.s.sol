// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

import {Script} from "forge-std/Script.sol";
import {console} from "forge-std/console.sol";
import {YellowOTC} from "../src/YellowOTC.sol";
import {SimpleOTC} from "../src/SimpleOTC.sol";
import {NitroAdjudicator} from "../src/NitroAdjudicator.sol";
import {MultiAssetHolder} from "../src/MultiAssetHolder.sol";

contract DeployLive is Script {
    function run() external {
        uint256 deployerPrivateKey = vm.envUint("PRIVATE_KEY");
        vm.startBroadcast(deployerPrivateKey);
        
        address deployer = vm.addr(deployerPrivateKey);
        console.log("=== YELLOW NETWORK LIVE DEPLOYMENT ===");
        console.log("Deployer:", deployer);
        console.log("Chain ID:", block.chainid);
        console.log("Balance:", deployer.balance / 1e18, "ETH");
        
        // Deploy Nitro Adjudicator (ERC-7824 core)
        console.log("1. Deploying NitroAdjudicator...");
        NitroAdjudicator nitroAdjudicator = new NitroAdjudicator();
        console.log("   NitroAdjudicator:", address(nitroAdjudicator));
        
        // Deploy Multi Asset Holder
        console.log("2. Deploying MultiAssetHolder...");
        MultiAssetHolder assetHolder = new MultiAssetHolder();
        console.log("   MultiAssetHolder:", address(assetHolder));
        
        // Deploy Simple OTC (basic functionality)
        console.log("3. Deploying SimpleOTC...");
        SimpleOTC simpleOTC = new SimpleOTC();
        console.log("   SimpleOTC:", address(simpleOTC));
        
        // Deploy Yellow OTC (main contract)
        console.log("4. Deploying YellowOTC...");
        YellowOTC yellowOTC = new YellowOTC(address(nitroAdjudicator));
        console.log("   YellowOTC (MAIN):", address(yellowOTC));
        
        console.log("");
        console.log("=== DEPLOYMENT COMPLETE ===");
        console.log("Network:", block.chainid == 11155111 ? "Sepolia Testnet" : "Other");
        console.log("");
        console.log("Contract Addresses:");
        console.log("NitroAdjudicator:  ", address(nitroAdjudicator));
        console.log("MultiAssetHolder:  ", address(assetHolder));
        console.log("SimpleOTC:         ", address(simpleOTC));
        console.log("YellowOTC:         ", address(yellowOTC));
        console.log("");
        console.log("SUCCESS: Yellow Network ERC-7824 contracts deployed!");
        console.log("Update your .env with these addresses");
        
        vm.stopBroadcast();
    }
}
