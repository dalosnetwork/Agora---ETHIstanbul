// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {Test, console} from "forge-std/Test.sol";
import {AgoraOTC} from "../src/AgoraOTC.sol";
import {Types} from "../src/libraries/Types.sol";
import {Errors} from "../src/libraries/Errors.sol";
import {MockERC20} from "./mocks/MockERC20.sol";

contract AgoraOTCTest is Test {
    AgoraOTC public otc;
    MockERC20 public weth;
    MockERC20 public dai;
    
    address public owner;
    address public feeVault;
    address public maker;
    address public taker;
    address public unauthorized;
    
    uint256 public constant FEE_BPS = 10; // 0.1%
    uint256 public constant POLYGON_CHAIN_ID = 137;
    uint256 public constant ETH_CHAIN_ID = 1;
    
    event DealCreated(
        uint256 indexed dealId,
        address indexed maker,
        address baseToken,
        uint256 baseAmount,
        address quoteToken,
        uint256 quoteAmount,
        uint256 makerChainId,
        uint256 takerChainId,
        Types.Visibility visibility,
        uint256 expiry
    );
    
    event DealFilled(uint256 indexed dealId, address indexed taker, uint256 timestamp);
    event DealCanceled(uint256 indexed dealId, address indexed maker, uint256 timestamp);
    event DealSettled(
        uint256 indexed dealId,
        address indexed maker,
        address indexed taker,
        uint256 baseAmount,
        uint256 quoteAmount,
        uint256 feeAmount,
        bytes32 channelId
    );

    function setUp() public {
        owner = makeAddr("owner");
        feeVault = makeAddr("feeVault");
        maker = makeAddr("maker");
        taker = makeAddr("taker");
        unauthorized = makeAddr("unauthorized");
        
        // Deploy mock tokens
        weth = new MockERC20("Wrapped Ether", "WETH", 18);
        dai = new MockERC20("Dai Stablecoin", "DAI", 18);
        
        // Deploy OTC contract
        vm.prank(owner);
        otc = new AgoraOTC(feeVault, FEE_BPS);
        
        // Mint tokens
        weth.mint(maker, 10 ether);
        dai.mint(taker, 50000 ether);
        
        // Approve contract
        vm.prank(maker);
        weth.approve(address(otc), type(uint256).max);
        
        vm.prank(taker);
        dai.approve(address(otc), type(uint256).max);
    }
    
    function testConstructor() public {
        assertEq(otc.owner(), owner);
        assertEq(otc.feeVault(), feeVault);
        assertEq(otc.feeBps(), FEE_BPS);
        assertEq(otc.dealCounter(), 1);
        assertFalse(otc.paused());
    }
    
    function testCreatePublicDeal() public {
        uint256 baseAmount = 1 ether;
        uint256 quoteAmount = 4000 ether;
        uint256 expiry = block.timestamp + 1 hours;
        address[] memory whitelist = new address[](0);
        
        vm.expectEmit(true, true, false, true);
        emit DealCreated(
            1,
            maker,
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PUBLIC,
            expiry
        );
        
        // Mock chain ID for this test
        vm.chainId(POLYGON_CHAIN_ID);
        
        vm.prank(maker);
        uint256 dealId = otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PUBLIC,
            whitelist,
            expiry
        );
        
        assertEq(dealId, 1);
        
        Types.Deal memory deal = otc.getDeal(dealId);
        assertEq(deal.id, dealId);
        assertEq(deal.maker, maker);
        assertEq(deal.baseToken, address(weth));
        assertEq(deal.baseAmount, baseAmount);
        assertEq(deal.quoteToken, address(dai));
        assertEq(deal.quoteAmount, quoteAmount);
        assertEq(uint8(deal.visibility), uint8(Types.Visibility.PUBLIC));
        assertEq(uint8(deal.status), uint8(Types.DealStatus.PENDING));
        
        // Check tokens were locked
        assertEq(weth.balanceOf(address(otc)), baseAmount);
        assertEq(weth.balanceOf(maker), 10 ether - baseAmount);
    }
    
    function testCreatePrivateDeal() public {
        uint256 baseAmount = 1 ether;
        uint256 quoteAmount = 4000 ether;
        uint256 expiry = block.timestamp + 1 hours;
        address[] memory whitelist = new address[](1);
        whitelist[0] = taker;
        
        vm.chainId(POLYGON_CHAIN_ID);
        
        vm.prank(maker);
        uint256 dealId = otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PRIVATE,
            whitelist,
            expiry
        );
        
        assertTrue(otc.isWhitelisted(dealId, taker));
        assertFalse(otc.isWhitelisted(dealId, unauthorized));
    }
    
    function testCreateDealInvalidInputs() public {
        uint256 baseAmount = 1 ether;
        uint256 quoteAmount = 4000 ether;
        uint256 expiry = block.timestamp + 1 hours;
        address[] memory whitelist = new address[](0);
        
        vm.startPrank(maker);
        
        // Invalid base token
        vm.expectRevert(Errors.InvalidBaseToken.selector);
        otc.createDeal(
            address(0),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PUBLIC,
            whitelist,
            expiry
        );
        
        // Invalid base amount
        vm.expectRevert(Errors.InvalidBaseAmount.selector);
        otc.createDeal(
            address(weth),
            0,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PUBLIC,
            whitelist,
            expiry
        );
        
        // Same chain trade
        vm.expectRevert(Errors.SameChainTrade.selector);
        otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            POLYGON_CHAIN_ID,
            Types.Visibility.PUBLIC,
            whitelist,
            expiry
        );
        
        // Expired deal
        vm.expectRevert(Errors.InvalidExpiry.selector);
        otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PUBLIC,
            whitelist,
            block.timestamp - 1
        );
        
        vm.stopPrank();
    }
    
    function testFillPublicDeal() public {
        // Create deal
        uint256 baseAmount = 1 ether;
        uint256 quoteAmount = 4000 ether;
        uint256 expiry = block.timestamp + 1 hours;
        address[] memory whitelist = new address[](0);
        
        vm.chainId(POLYGON_CHAIN_ID);
        vm.prank(maker);
        uint256 dealId = otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PUBLIC,
            whitelist,
            expiry
        );
        
        // Fill deal
        vm.chainId(ETH_CHAIN_ID);
        vm.expectEmit(true, true, false, true);
        emit DealFilled(dealId, taker, block.timestamp);
        
        vm.prank(taker);
        otc.fillPublicDeal(dealId);
        
        Types.Deal memory deal = otc.getDeal(dealId);
        assertEq(uint8(deal.status), uint8(Types.DealStatus.FILLED));
        assertEq(deal.taker, taker);
        
        // Check tokens were locked
        assertEq(dai.balanceOf(address(otc)), quoteAmount);
        assertEq(dai.balanceOf(taker), 50000 ether - quoteAmount);
        
        // Check settlement was created
        Types.Settlement memory settlement = otc.getSettlement(dealId);
        assertEq(settlement.dealId, dealId);
        assertEq(settlement.maker, maker);
        assertEq(settlement.taker, taker);
        assertEq(settlement.baseAmount, baseAmount);
        
        uint256 expectedFee = (quoteAmount * FEE_BPS) / 10000;
        assertEq(settlement.feeAmount, expectedFee);
        assertEq(settlement.quoteAmount, quoteAmount - expectedFee);
    }
    
    function testFillPrivateDeal() public {
        // Create private deal
        uint256 baseAmount = 1 ether;
        uint256 quoteAmount = 4000 ether;
        uint256 expiry = block.timestamp + 1 hours;
        address[] memory whitelist = new address[](1);
        whitelist[0] = taker;
        
        vm.chainId(POLYGON_CHAIN_ID);
        vm.prank(maker);
        uint256 dealId = otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PRIVATE,
            whitelist,
            expiry
        );
        
        // Authorized taker can fill
        vm.chainId(ETH_CHAIN_ID);
        vm.prank(taker);
        otc.fillPrivateDeal(dealId);
        
        Types.Deal memory deal = otc.getDeal(dealId);
        assertEq(uint8(deal.status), uint8(Types.DealStatus.FILLED));
        assertEq(deal.taker, taker);
    }
    
    function testFillPrivateDealUnauthorized() public {
        // Create private deal
        uint256 baseAmount = 1 ether;
        uint256 quoteAmount = 4000 ether;
        uint256 expiry = block.timestamp + 1 hours;
        address[] memory whitelist = new address[](1);
        whitelist[0] = taker;
        
        vm.chainId(POLYGON_CHAIN_ID);
        vm.prank(maker);
        uint256 dealId = otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PRIVATE,
            whitelist,
            expiry
        );
        
        // Unauthorized user cannot fill
        vm.prank(unauthorized);
        vm.expectRevert(Errors.NotWhitelisted.selector);
        otc.fillPrivateDeal(dealId);
    }
    
    function testCancelDeal() public {
        // Create deal
        uint256 baseAmount = 1 ether;
        uint256 quoteAmount = 4000 ether;
        uint256 expiry = block.timestamp + 1 hours;
        address[] memory whitelist = new address[](0);
        
        vm.chainId(POLYGON_CHAIN_ID);
        vm.prank(maker);
        uint256 dealId = otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PUBLIC,
            whitelist,
            expiry
        );
        
        // Cancel deal
        vm.expectEmit(true, true, false, true);
        emit DealCanceled(dealId, maker, block.timestamp);
        
        vm.prank(maker);
        otc.cancelDeal(dealId);
        
        Types.Deal memory deal = otc.getDeal(dealId);
        assertEq(uint8(deal.status), uint8(Types.DealStatus.CANCELED));
        
        // Check tokens were returned
        assertEq(weth.balanceOf(address(otc)), 0);
        assertEq(weth.balanceOf(maker), 10 ether);
    }
    
    function testCancelDealUnauthorized() public {
        // Create deal
        uint256 baseAmount = 1 ether;
        uint256 quoteAmount = 4000 ether;
        uint256 expiry = block.timestamp + 1 hours;
        address[] memory whitelist = new address[](0);
        
        vm.chainId(POLYGON_CHAIN_ID);
        vm.prank(maker);
        uint256 dealId = otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PUBLIC,
            whitelist,
            expiry
        );
        
        // Unauthorized cancellation
        vm.prank(unauthorized);
        vm.expectRevert(Errors.NotMaker.selector);
        otc.cancelDeal(dealId);
    }
    
    function testExpireDeal() public {
        // Create deal
        uint256 baseAmount = 1 ether;
        uint256 quoteAmount = 4000 ether;
        uint256 expiry = block.timestamp + 1 hours;
        address[] memory whitelist = new address[](0);
        
        vm.chainId(POLYGON_CHAIN_ID);
        vm.prank(maker);
        uint256 dealId = otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PUBLIC,
            whitelist,
            expiry
        );
        
        // Fast forward past expiry
        vm.warp(expiry + 1);
        
        // Expire deal
        otc.expireDeal(dealId);
        
        Types.Deal memory deal = otc.getDeal(dealId);
        assertEq(uint8(deal.status), uint8(Types.DealStatus.EXPIRED));
        
        // Check tokens were returned
        assertEq(weth.balanceOf(address(otc)), 0);
        assertEq(weth.balanceOf(maker), 10 ether);
    }
    
    function testSettlement() public {
        // Create and fill deal
        uint256 baseAmount = 1 ether;
        uint256 quoteAmount = 4000 ether;
        uint256 expiry = block.timestamp + 1 hours;
        address[] memory whitelist = new address[](0);
        
        vm.chainId(POLYGON_CHAIN_ID);
        vm.prank(maker);
        uint256 dealId = otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PUBLIC,
            whitelist,
            expiry
        );
        
        vm.chainId(ETH_CHAIN_ID);
        vm.prank(taker);
        otc.fillPublicDeal(dealId);
        
        // Request settlement
        bytes memory proof = abi.encode("settlement_proof");
        otc.requestSettlement(dealId, proof);
        
        // Create mock channel state
        Types.ChannelState memory channelState = Types.ChannelState({
            channelId: keccak256(abi.encodePacked(dealId, maker, taker, block.timestamp)),
            turnNum: 2,
            isFinal: true,
            challengeDuration: 3600,
            outcome: abi.encode("final_outcome"),
            appData: abi.encode("app_data"),
            numParticipants: 2,
            participants: new address[](2)
        });
        channelState.participants[0] = maker;
        channelState.participants[1] = taker;
        
        bytes[] memory signatures = new bytes[](2);
        signatures[0] = abi.encodePacked("maker_sig");
        signatures[1] = abi.encodePacked("taker_sig");
        
        // Finalize settlement
        vm.expectEmit(true, true, false, true);
        emit DealSettled(
            dealId,
            maker,
            taker,
            baseAmount,
            quoteAmount - (quoteAmount * FEE_BPS) / 10000,
            (quoteAmount * FEE_BPS) / 10000,
            channelState.channelId
        );
        
        otc.finalizeSettlement(dealId, channelState, signatures);
        
        Types.Deal memory deal = otc.getDeal(dealId);
        assertEq(uint8(deal.status), uint8(Types.DealStatus.SETTLED));
    }
    
    function testAdminFunctions() public {
        // Test fee vault update
        address newFeeVault = makeAddr("newFeeVault");
        
        vm.prank(owner);
        otc.setFeeVault(newFeeVault);
        assertEq(otc.feeVault(), newFeeVault);
        
        // Test fee bps update
        uint256 newFeeBps = 20;
        
        vm.prank(owner);
        otc.setFeeBps(newFeeBps);
        assertEq(otc.feeBps(), newFeeBps);
        
        // Test pause
        vm.prank(owner);
        otc.setPaused(true);
        assertTrue(otc.paused());
        
        // Test unauthorized admin calls
        vm.prank(unauthorized);
        vm.expectRevert(Errors.OnlyOwner.selector);
        otc.setFeeVault(newFeeVault);
    }
    
    function testPausedContract() public {
        // Pause contract
        vm.prank(owner);
        otc.setPaused(true);
        
        // Try to create deal while paused
        uint256 baseAmount = 1 ether;
        uint256 quoteAmount = 4000 ether;
        uint256 expiry = block.timestamp + 1 hours;
        address[] memory whitelist = new address[](0);
        
        vm.prank(maker);
        vm.expectRevert(Errors.ContractPaused.selector);
        otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PUBLIC,
            whitelist,
            expiry
        );
    }
    
    function testGasReport() public {
        uint256 baseAmount = 1 ether;
        uint256 quoteAmount = 4000 ether;
        uint256 expiry = block.timestamp + 1 hours;
        address[] memory whitelist = new address[](0);
        
        // Measure gas for deal creation
        vm.chainId(POLYGON_CHAIN_ID);
        uint256 gasBefore = gasleft();
        
        vm.prank(maker);
        uint256 dealId = otc.createDeal(
            address(weth),
            baseAmount,
            address(dai),
            quoteAmount,
            POLYGON_CHAIN_ID,
            ETH_CHAIN_ID,
            Types.Visibility.PUBLIC,
            whitelist,
            expiry
        );
        
        uint256 gasUsed = gasBefore - gasleft();
        console.log("Gas used for createDeal:", gasUsed);
        
        // Measure gas for filling deal
        vm.chainId(ETH_CHAIN_ID);
        gasBefore = gasleft();
        
        vm.prank(taker);
        otc.fillPublicDeal(dealId);
        
        gasUsed = gasBefore - gasleft();
        console.log("Gas used for fillDeal:", gasUsed);
    }
}
