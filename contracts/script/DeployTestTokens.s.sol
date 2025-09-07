// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

import {Script} from "forge-std/Script.sol";
import {console} from "forge-std/console.sol";
import {TestToken} from "../src/TestToken.sol";

contract DeployTestTokens is Script {
    function run() external {
        uint256 deployerPrivateKey = vm.envUint("PRIVATE_KEY");
        vm.startBroadcast(deployerPrivateKey);
        
        address deployer = vm.addr(deployerPrivateKey);
        console.log("=== DEPLOYING TEST TOKENS ===");
        console.log("Deployer:", deployer);
        console.log("Chain ID:", block.chainid);
        
        // Deploy Test USDC (6 decimals)
        console.log("1. Deploying Test USDC...");
        TestToken testUSDC = new TestToken("Test USDC", "tUSDC", 6, 1000000); // 1M USDC
        console.log("   Test USDC:", address(testUSDC));
        
        // Deploy Test WETH (18 decimals)
        console.log("2. Deploying Test WETH...");
        TestToken testWETH = new TestToken("Test WETH", "tWETH", 18, 1000); // 1K WETH
        console.log("   Test WETH:", address(testWETH));
        
        // Deploy Test DAI (18 decimals)
        console.log("3. Deploying Test DAI...");
        TestToken testDAI = new TestToken("Test DAI", "tDAI", 18, 1000000); // 1M DAI
        console.log("   Test DAI:", address(testDAI));
        
        // Mint initial tokens to deployer
        console.log("4. Minting initial tokens...");
        testUSDC.faucet(10000); // 10K USDC
        testWETH.faucet(100);   // 100 WETH  
        testDAI.faucet(10000);  // 10K DAI
        
        console.log("");
        console.log("=== TEST TOKENS DEPLOYED ===");
        console.log("Test USDC:  ", address(testUSDC));
        console.log("Test WETH:  ", address(testWETH));
        console.log("Test DAI:   ", address(testDAI));
        console.log("");
        console.log("Deployer balances:");
        console.log("- USDC:", testUSDC.balanceOf(deployer) / 10**6);
        console.log("- WETH:", testWETH.balanceOf(deployer) / 10**18);
        console.log("- DAI: ", testDAI.balanceOf(deployer) / 10**18);
        
        vm.stopBroadcast();
    }
}
