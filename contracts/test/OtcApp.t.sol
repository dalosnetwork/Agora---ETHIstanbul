// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {Test, console} from "forge-std/Test.sol";
import {OtcApp} from "../src/apps/OtcApp.sol";
import {Types} from "../src/libraries/Types.sol";
import {Errors} from "../src/libraries/Errors.sol";

contract OtcAppTest is Test {
    OtcApp public otcApp;
    
    address public maker;
    address public taker;
    address public feeVault;
    address public baseToken;
    address public quoteToken;
    
    uint256 public constant DEAL_ID = 1;
    uint256 public constant BASE_AMOUNT = 1 ether;
    uint256 public constant QUOTE_AMOUNT = 4000 ether;
    uint256 public constant FEE_AMOUNT = 4 ether; // 0.1% of 4000
    uint256 public constant DEADLINE = 1000000;
    uint256 public constant CHALLENGE_DURATION = 3600;

    function setUp() public {
        otcApp = new OtcApp();
        
        maker = makeAddr("maker");
        taker = makeAddr("taker");
        feeVault = makeAddr("feeVault");
        baseToken = makeAddr("baseToken");
        quoteToken = makeAddr("quoteToken");
    }
    
    function testConstants() public {
        assertEq(otcApp.APP_ID(), keccak256("OTC_APP_V1"));
        assertEq(otcApp.MAX_PARTICIPANTS(), 2);
        assertEq(otcApp.DEFAULT_CHALLENGE_DURATION(), 3600);
    }
    
    function testInitializeChannel() public {
        address[] memory participants = new address[](2);
        participants[0] = maker;
        participants[1] = taker;
        
        bytes32 channelId = otcApp.initializeChannel(
            participants,
            CHALLENGE_DURATION,
            DEAL_ID,
            baseToken,
            BASE_AMOUNT,
            quoteToken,
            QUOTE_AMOUNT,
            FEE_AMOUNT,
            feeVault,
            DEADLINE
        );
        
        // Channel ID should be deterministic
        bytes32 expectedChannelId = keccak256(abi.encodePacked(
            otcApp.APP_ID(),
            maker,
            taker,
            DEAL_ID,
            block.timestamp
        ));
        
        assertEq(channelId, expectedChannelId);
    }
    
    function testInitializeChannelInvalidParticipants() public {
        address[] memory participants = new address[](3); // Invalid - should be 2
        participants[0] = maker;
        participants[1] = taker;
        participants[2] = makeAddr("third");
        
        vm.expectRevert(Errors.InvalidParticipantCount.selector);
        otcApp.initializeChannel(
            participants,
            CHALLENGE_DURATION,
            DEAL_ID,
            baseToken,
            BASE_AMOUNT,
            quoteToken,
            QUOTE_AMOUNT,
            FEE_AMOUNT,
            feeVault,
            DEADLINE
        );
    }
    
    function testCreateInitialState() public {
        address[] memory participants = new address[](2);
        participants[0] = maker;
        participants[1] = taker;
        
        Types.FixedPart memory fixedPart = Types.FixedPart({
            chainId: block.chainid,
            participants: participants,
            challengeDuration: CHALLENGE_DURATION,
            appDefinition: address(otcApp),
            appData: DEAL_ID
        });
        
        Types.State memory state = otcApp.createInitialState(
            fixedPart,
            DEAL_ID,
            baseToken,
            BASE_AMOUNT,
            quoteToken,
            QUOTE_AMOUNT,
            FEE_AMOUNT,
            feeVault,
            DEADLINE
        );
        
        assertEq(state.fixedPart.chainId, block.chainid);
        assertEq(state.fixedPart.participants.length, 2);
        assertEq(state.fixedPart.participants[0], maker);
        assertEq(state.fixedPart.participants[1], taker);
        assertEq(state.variablePart.turnNum, 0);
        assertFalse(state.variablePart.isFinal);
        
        // Decode and verify app data
        OtcApp.OtcAppData memory appData = abi.decode(state.variablePart.appData, (OtcApp.OtcAppData));
        assertEq(appData.dealId, DEAL_ID);
        assertEq(appData.baseToken, baseToken);
        assertEq(appData.baseAmount, BASE_AMOUNT);
        assertEq(appData.quoteToken, quoteToken);
        assertEq(appData.quoteAmount, QUOTE_AMOUNT);
        assertEq(appData.feeAmount, FEE_AMOUNT);
        assertEq(appData.feeVault, feeVault);
        assertEq(appData.deadline, DEADLINE);
        assertFalse(appData.isFinalized);
    }
    
    function testValidTransition() public {
        address[] memory participants = new address[](2);
        participants[0] = maker;
        participants[1] = taker;
        
        Types.FixedPart memory fixedPart = Types.FixedPart({
            chainId: block.chainid,
            participants: participants,
            challengeDuration: CHALLENGE_DURATION,
            appDefinition: address(otcApp),
            appData: DEAL_ID
        });
        
        Types.State memory fromState = Types.State({
            fixedPart: fixedPart,
            variablePart: Types.VariablePart({
                outcome: "",
                appData: abi.encode("app_data"),
                turnNum: 0,
                isFinal: false
            })
        });
        
        Types.State memory toState = Types.State({
            fixedPart: fixedPart,
            variablePart: Types.VariablePart({
                outcome: "",
                appData: abi.encode("updated_app_data"),
                turnNum: 1,
                isFinal: false
            })
        });
        
        // Maker's turn (turn 0 % 2 = 0, so participants[0] = maker)
        assertTrue(otcApp.validTransition(fromState, toState, maker));
        
        // Invalid signer (should be maker's turn)
        assertFalse(otcApp.validTransition(fromState, toState, taker));
        
        // Invalid turn number (not incrementing)
        toState.variablePart.turnNum = 0;
        assertFalse(otcApp.validTransition(fromState, toState, maker));
    }
    
    function testFinalizeTrade() public {
        address[] memory participants = new address[](2);
        participants[0] = maker;
        participants[1] = taker;
        
        Types.FixedPart memory fixedPart = Types.FixedPart({
            chainId: block.chainid,
            participants: participants,
            challengeDuration: CHALLENGE_DURATION,
            appDefinition: address(otcApp),
            appData: DEAL_ID
        });
        
        OtcApp.OtcAppData memory appData = OtcApp.OtcAppData({
            dealId: DEAL_ID,
            baseToken: baseToken,
            baseAmount: BASE_AMOUNT,
            quoteToken: quoteToken,
            quoteAmount: QUOTE_AMOUNT,
            feeAmount: FEE_AMOUNT,
            feeVault: feeVault,
            deadline: DEADLINE,
            isFinalized: false
        });
        
        Types.State memory currentState = Types.State({
            fixedPart: fixedPart,
            variablePart: Types.VariablePart({
                outcome: "",
                appData: abi.encode(appData),
                turnNum: 1,
                isFinal: false
            })
        });
        
        Types.State memory finalState = otcApp.finalizeTrade(currentState);
        
        assertTrue(finalState.variablePart.isFinal);
        assertEq(finalState.variablePart.turnNum, 2);
        
        // Decode final app data
        OtcApp.OtcAppData memory finalAppData = abi.decode(finalState.variablePart.appData, (OtcApp.OtcAppData));
        assertTrue(finalAppData.isFinalized);
        
        // Verify outcome was generated
        assertTrue(finalState.variablePart.outcome.length > 0);
        
        // Decode and verify allocations
        OtcApp.ParticipantAllocation[] memory allocations = abi.decode(
            finalState.variablePart.outcome, 
            (OtcApp.ParticipantAllocation[])
        );
        
        assertEq(allocations.length, 3);
        
        // Maker allocation (quote tokens minus fee)
        assertEq(allocations[0].participant, maker);
        assertEq(allocations[0].token, quoteToken);
        assertEq(allocations[0].amount, QUOTE_AMOUNT - FEE_AMOUNT);
        
        // Taker allocation (base tokens)
        assertEq(allocations[1].participant, taker);
        assertEq(allocations[1].token, baseToken);
        assertEq(allocations[1].amount, BASE_AMOUNT);
        
        // Fee vault allocation
        assertEq(allocations[2].participant, feeVault);
        assertEq(allocations[2].token, quoteToken);
        assertEq(allocations[2].amount, FEE_AMOUNT);
    }
    
    function testGetOutcome() public {
        address[] memory participants = new address[](2);
        participants[0] = maker;
        participants[1] = taker;
        
        Types.FixedPart memory fixedPart = Types.FixedPart({
            chainId: block.chainid,
            participants: participants,
            challengeDuration: CHALLENGE_DURATION,
            appDefinition: address(otcApp),
            appData: DEAL_ID
        });
        
        OtcApp.OtcAppData memory appData = OtcApp.OtcAppData({
            dealId: DEAL_ID,
            baseToken: baseToken,
            baseAmount: BASE_AMOUNT,
            quoteToken: quoteToken,
            quoteAmount: QUOTE_AMOUNT,
            feeAmount: FEE_AMOUNT,
            feeVault: feeVault,
            deadline: DEADLINE,
            isFinalized: true
        });
        
        Types.State memory finalState = Types.State({
            fixedPart: fixedPart,
            variablePart: Types.VariablePart({
                outcome: "",
                appData: abi.encode(appData),
                turnNum: 2,
                isFinal: true
            })
        });
        
        bytes memory outcome = otcApp.getOutcome(finalState);
        
        // Decode and verify allocations
        OtcApp.ParticipantAllocation[] memory allocations = abi.decode(
            outcome, 
            (OtcApp.ParticipantAllocation[])
        );
        
        assertEq(allocations.length, 3);
        assertEq(allocations[0].participant, maker);
        assertEq(allocations[1].participant, taker);
        assertEq(allocations[2].participant, feeVault);
    }
    
    function testGetOutcomeNotFinalized() public {
        address[] memory participants = new address[](2);
        participants[0] = maker;
        participants[1] = taker;
        
        Types.FixedPart memory fixedPart = Types.FixedPart({
            chainId: block.chainid,
            participants: participants,
            challengeDuration: CHALLENGE_DURATION,
            appDefinition: address(otcApp),
            appData: DEAL_ID
        });
        
        Types.State memory nonFinalState = Types.State({
            fixedPart: fixedPart,
            variablePart: Types.VariablePart({
                outcome: "",
                appData: abi.encode("app_data"),
                turnNum: 1,
                isFinal: false // Not finalized
            })
        });
        
        vm.expectRevert(Errors.ChannelNotFinalized.selector);
        otcApp.getOutcome(nonFinalState);
    }
    
    function testIsTimedOut() public {
        address[] memory participants = new address[](2);
        participants[0] = maker;
        participants[1] = taker;
        
        Types.FixedPart memory fixedPart = Types.FixedPart({
            chainId: block.chainid,
            participants: participants,
            challengeDuration: CHALLENGE_DURATION,
            appDefinition: address(otcApp),
            appData: DEAL_ID
        });
        
        OtcApp.OtcAppData memory appData = OtcApp.OtcAppData({
            dealId: DEAL_ID,
            baseToken: baseToken,
            baseAmount: BASE_AMOUNT,
            quoteToken: quoteToken,
            quoteAmount: QUOTE_AMOUNT,
            feeAmount: FEE_AMOUNT,
            feeVault: feeVault,
            deadline: block.timestamp + 1 hours,
            isFinalized: false
        });
        
        Types.State memory state = Types.State({
            fixedPart: fixedPart,
            variablePart: Types.VariablePart({
                outcome: "",
                appData: abi.encode(appData),
                turnNum: 1,
                isFinal: false
            })
        });
        
        // Not timed out yet
        assertFalse(otcApp.isTimedOut(state));
        
        // Fast forward past deadline
        vm.warp(block.timestamp + 2 hours);
        assertTrue(otcApp.isTimedOut(state));
    }
    
    function testGetAppData() public {
        OtcApp.OtcAppData memory originalAppData = OtcApp.OtcAppData({
            dealId: DEAL_ID,
            baseToken: baseToken,
            baseAmount: BASE_AMOUNT,
            quoteToken: quoteToken,
            quoteAmount: QUOTE_AMOUNT,
            feeAmount: FEE_AMOUNT,
            feeVault: feeVault,
            deadline: DEADLINE,
            isFinalized: false
        });
        
        Types.State memory state = Types.State({
            fixedPart: Types.FixedPart({
                chainId: block.chainid,
                participants: new address[](2),
                challengeDuration: CHALLENGE_DURATION,
                appDefinition: address(otcApp),
                appData: DEAL_ID
            }),
            variablePart: Types.VariablePart({
                outcome: "",
                appData: abi.encode(originalAppData),
                turnNum: 1,
                isFinal: false
            })
        });
        
        OtcApp.OtcAppData memory retrievedAppData = otcApp.getAppData(state);
        
        assertEq(retrievedAppData.dealId, DEAL_ID);
        assertEq(retrievedAppData.baseToken, baseToken);
        assertEq(retrievedAppData.baseAmount, BASE_AMOUNT);
        assertEq(retrievedAppData.quoteToken, quoteToken);
        assertEq(retrievedAppData.quoteAmount, QUOTE_AMOUNT);
        assertEq(retrievedAppData.feeAmount, FEE_AMOUNT);
        assertEq(retrievedAppData.feeVault, feeVault);
        assertEq(retrievedAppData.deadline, DEADLINE);
        assertFalse(retrievedAppData.isFinalized);
    }
    
    function testHashState() public {
        address[] memory participants = new address[](2);
        participants[0] = maker;
        participants[1] = taker;
        
        Types.State memory state = Types.State({
            fixedPart: Types.FixedPart({
                chainId: block.chainid,
                participants: participants,
                challengeDuration: CHALLENGE_DURATION,
                appDefinition: address(otcApp),
                appData: DEAL_ID
            }),
            variablePart: Types.VariablePart({
                outcome: "",
                appData: abi.encode("app_data"),
                turnNum: 1,
                isFinal: false
            })
        });
        
        bytes32 hash1 = otcApp.hashState(state);
        bytes32 hash2 = otcApp.hashState(state);
        
        // Same state should produce same hash
        assertEq(hash1, hash2);
        
        // Different state should produce different hash
        state.variablePart.turnNum = 2;
        bytes32 hash3 = otcApp.hashState(state);
        assertNotEq(hash1, hash3);
    }
}
