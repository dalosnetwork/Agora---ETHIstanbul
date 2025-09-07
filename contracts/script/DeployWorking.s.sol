// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

import {Script} from "forge-std/Script.sol";
import {console} from "forge-std/console.sol";
import {YellowOTC} from "../src/YellowOTC.sol";
import {SimpleOTC} from "../src/SimpleOTC.sol";
import {NitroAdjudicator} from "../src/NitroAdjudicator.sol";
import {MultiAssetHolder} from "../src/MultiAssetHolder.sol";

contract DeployWorking is Script {
    function run() external {
        uint256 deployerPrivateKey = vm.envUint("PRIVATE_KEY");
        vm.startBroadcast(deployerPrivateKey);
        
        address deployer = vm.addr(deployerPrivateKey);
        console.log("=== Yellow Network ERC-7824 OTC Deployment ===");
        console.log("Deployer:", deployer);
        console.log("Chain ID:", block.chainid);
        console.log("Balance:", deployer.balance / 1e18, "ETH");
        
        // Deploy Nitro Adjudicator (ERC-7824 core)
        console.log("\n1. Deploying NitroAdjudicator...");
        NitroAdjudicator nitroAdjudicator = new NitroAdjudicator();
        console.log("   NitroAdjudicator deployed at:", address(nitroAdjudicator));
        
        // Deploy Multi Asset Holder
        console.log("\n2. Deploying MultiAssetHolder...");
        MultiAssetHolder assetHolder = new MultiAssetHolder();
        console.log("   MultiAssetHolder deployed at:", address(assetHolder));
        
        // Deploy Simple OTC (basic functionality)
        console.log("\n3. Deploying SimpleOTC...");
        SimpleOTC simpleOTC = new SimpleOTC();
        console.log("   SimpleOTC deployed at:", address(simpleOTC));
        
        // Deploy Yellow OTC (with ERC-7824 integration)
        console.log("\n4. Deploying YellowOTC (Main Contract)...");
        YellowOTC yellowOTC = new YellowOTC(address(nitroAdjudicator));
        console.log("   YellowOTC deployed at:", address(yellowOTC));
        
        console.log("\n=== DEPLOYMENT SUCCESSFUL ===");
        console.log("Network:", block.chainid == 11155111 ? "Sepolia Testnet" : "Unknown");
        console.log("Gas used for deployment");
        console.log("");
        console.log("=== Contract Addresses ===");
        console.log("NitroAdjudicator:  ", address(nitroAdjudicator));
        console.log("MultiAssetHolder:  ", address(assetHolder));
        console.log("SimpleOTC:         ", address(simpleOTC));
        console.log("YellowOTC (MAIN):  ", address(yellowOTC));
        console.log("");
        console.log("Ready for Yellow Network integration!");
        console.log("Update your .env with these addresses");
        
        vm.stopBroadcast();
    }
}
