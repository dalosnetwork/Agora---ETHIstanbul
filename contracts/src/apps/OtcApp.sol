// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {Types} from "../libraries/Types.sol";
import {Errors} from "../libraries/Errors.sol";

/// @title OtcApp
/// @notice Nitro/Nitrolite application for OTC trading
/// @dev Implements state channel application logic following ERC-7824 patterns
contract OtcApp {
    
    /*//////////////////////////////////////////////////////////////
                                CONSTANTS
    //////////////////////////////////////////////////////////////*/
    
    /// @notice Application identifier
    bytes32 public constant APP_ID = keccak256("OTC_APP_V1");
    
    /// @notice Maximum number of participants in a channel
    uint8 public constant MAX_PARTICIPANTS = 2;
    
    /// @notice Default challenge duration (1 hour)
    uint256 public constant DEFAULT_CHALLENGE_DURATION = 3600;

    /*//////////////////////////////////////////////////////////////
                                STRUCTS
    //////////////////////////////////////////////////////////////*/
    
    /// @notice OTC-specific application data
    struct OtcAppData {
        uint256 dealId;
        address baseToken;
        uint256 baseAmount;
        address quoteToken;
        uint256 quoteAmount;
        uint256 feeAmount;
        address feeVault;
        uint256 deadline;
        bool isFinalized;
    }
    
    /// @notice Participant allocation in the outcome
    struct ParticipantAllocation {
        address participant;
        address token;
        uint256 amount;
        uint8 allocationType; // 0: simple, 1: guarantee
    }

    /*//////////////////////////////////////////////////////////////
                                EVENTS
    //////////////////////////////////////////////////////////////*/
    
    event OtcChannelOpened(
        bytes32 indexed channelId,
        address indexed maker,
        address indexed taker,
        uint256 dealId
    );
    
    event OtcStateUpdated(
        bytes32 indexed channelId,
        uint256 turnNum,
        bytes32 stateHash
    );
    
    event OtcChannelFinalized(
        bytes32 indexed channelId,
        uint256 dealId,
        address maker,
        address taker
    );
    
    event AllocationGenerated(
        bytes32 indexed channelId,
        uint256 dealId,
        bytes outcome
    );

    /*//////////////////////////////////////////////////////////////
                           STATE TRANSITIONS
    //////////////////////////////////////////////////////////////*/
    
    /// @notice Validate a state transition
    /// @param fromState Previous state
    /// @param toState New state
    /// @param signer Address that signed this transition
    /// @return True if transition is valid
    function validTransition(
        Types.State calldata fromState,
        Types.State calldata toState,
        address signer
    ) external pure returns (bool) {
        // Validate fixed part hasn't changed
        if (!_isFixedPartEqual(fromState.fixedPart, toState.fixedPart)) {
            return false;
        }
        
        // Validate turn number progression
        if (toState.variablePart.turnNum <= fromState.variablePart.turnNum) {
            return false;
        }
        
        // Validate signer is a participant
        if (!_isParticipant(toState.fixedPart.participants, signer)) {
            return false;
        }
        
        // Validate turn-taking (alternating participants)
        uint256 expectedParticipantIndex = toState.variablePart.turnNum % toState.fixedPart.participants.length;
        if (toState.fixedPart.participants[expectedParticipantIndex] != signer) {
            return false;
        }
        
        return true;
    }
    
    /// @notice Generate outcome for finalized state
    /// @param state The finalized state
    /// @return outcome Encoded outcome allocations
    function getOutcome(Types.State calldata state) 
        external 
        pure 
        returns (bytes memory outcome) 
    {
        if (!state.variablePart.isFinal) {
            revert Errors.ChannelNotFinalized();
        }
        
        // Decode app data
        OtcAppData memory appData = abi.decode(state.variablePart.appData, (OtcAppData));
        
        // Generate allocations
        ParticipantAllocation[] memory allocations = new ParticipantAllocation[](3);
        
        // Maker gets quote tokens (minus fee)
        allocations[0] = ParticipantAllocation({
            participant: state.fixedPart.participants[0], // maker
            token: appData.quoteToken,
            amount: appData.quoteAmount - appData.feeAmount,
            allocationType: 0
        });
        
        // Taker gets base tokens
        allocations[1] = ParticipantAllocation({
            participant: state.fixedPart.participants[1], // taker
            token: appData.baseToken,
            amount: appData.baseAmount,
            allocationType: 0
        });
        
        // Fee vault gets fee
        allocations[2] = ParticipantAllocation({
            participant: appData.feeVault,
            token: appData.quoteToken,
            amount: appData.feeAmount,
            allocationType: 0
        });
        
        return abi.encode(allocations);
    }

    /*//////////////////////////////////////////////////////////////
                           CHANNEL LIFECYCLE
    //////////////////////////////////////////////////////////////*/
    
    /// @notice Initialize OTC channel
    /// @param participants Channel participants (maker, taker)
    /// @param challengeDuration Challenge period duration
    /// @param dealId Associated deal identifier
    /// @param baseToken Token being sold
    /// @param baseAmount Amount of base token
    /// @param quoteToken Token being bought
    /// @param quoteAmount Amount of quote token
    /// @param feeAmount Fee amount
    /// @param feeVault Fee recipient
    /// @param deadline Trade deadline
    /// @return channelId Generated channel identifier
    function initializeChannel(
        address[] calldata participants,
        uint256 challengeDuration,
        uint256 dealId,
        address baseToken,
        uint256 baseAmount,
        address quoteToken,
        uint256 quoteAmount,
        uint256 feeAmount,
        address feeVault,
        uint256 deadline
    ) external view returns (bytes32 channelId) {
        if (participants.length != 2) revert Errors.InvalidParticipantCount();
        if (challengeDuration == 0) challengeDuration = DEFAULT_CHALLENGE_DURATION;
        
        // Generate deterministic channel ID
        channelId = keccak256(abi.encodePacked(
            APP_ID,
            participants[0], // maker
            participants[1], // taker
            dealId,
            block.timestamp
        ));
        
        // Event will be emitted when channel is actually opened on-chain
        
        return channelId;
    }
    
    /// @notice Create initial state for OTC trade
    /// @param fixedPart Fixed channel parameters
    /// @param dealId Deal identifier
    /// @param baseToken Base token address
    /// @param baseAmount Base token amount
    /// @param quoteToken Quote token address  
    /// @param quoteAmount Quote token amount
    /// @param feeAmount Fee amount
    /// @param feeVault Fee vault address
    /// @param deadline Trade deadline
    /// @return state Initial channel state
    function createInitialState(
        Types.FixedPart calldata fixedPart,
        uint256 dealId,
        address baseToken,
        uint256 baseAmount,
        address quoteToken,
        uint256 quoteAmount,
        uint256 feeAmount,
        address feeVault,
        uint256 deadline
    ) external pure returns (Types.State memory state) {
        OtcAppData memory appData = OtcAppData({
            dealId: dealId,
            baseToken: baseToken,
            baseAmount: baseAmount,
            quoteToken: quoteToken,
            quoteAmount: quoteAmount,
            feeAmount: feeAmount,
            feeVault: feeVault,
            deadline: deadline,
            isFinalized: false
        });
        
        state.fixedPart = fixedPart;
        state.variablePart = Types.VariablePart({
            outcome: "",
            appData: abi.encode(appData),
            turnNum: 0,
            isFinal: false
        });
        
        return state;
    }
    
    /// @notice Finalize the OTC trade
    /// @param currentState Current channel state
    /// @return finalState Finalized state with outcome
    function finalizeTrade(Types.State calldata currentState) 
        external 
        pure 
        returns (Types.State memory finalState) 
    {
        // Decode current app data
        OtcAppData memory appData = abi.decode(currentState.variablePart.appData, (OtcAppData));
        
        // Mark as finalized
        appData.isFinalized = true;
        
        // Create final state
        finalState = currentState;
        finalState.variablePart.turnNum = currentState.variablePart.turnNum + 1;
        finalState.variablePart.isFinal = true;
        finalState.variablePart.appData = abi.encode(appData);
        
        // Generate outcome
        ParticipantAllocation[] memory allocations = new ParticipantAllocation[](3);
        
        allocations[0] = ParticipantAllocation({
            participant: currentState.fixedPart.participants[0],
            token: appData.quoteToken,
            amount: appData.quoteAmount - appData.feeAmount,
            allocationType: 0
        });
        
        allocations[1] = ParticipantAllocation({
            participant: currentState.fixedPart.participants[1],
            token: appData.baseToken,
            amount: appData.baseAmount,
            allocationType: 0
        });
        
        allocations[2] = ParticipantAllocation({
            participant: appData.feeVault,
            token: appData.quoteToken,
            amount: appData.feeAmount,
            allocationType: 0
        });
        
        finalState.variablePart.outcome = abi.encode(allocations);
        
        bytes32 channelId = keccak256(abi.encodePacked(
            APP_ID,
            currentState.fixedPart.participants[0],
            currentState.fixedPart.participants[1],
            appData.dealId
        ));
        
        // Event will be emitted when channel is actually finalized on-chain
        
        return finalState;
    }

    /*//////////////////////////////////////////////////////////////
                            UTILITY FUNCTIONS
    //////////////////////////////////////////////////////////////*/
    
    /// @notice Check if timeout has been reached
    /// @param state Current state
    /// @return True if timed out
    function isTimedOut(Types.State calldata state) external view returns (bool) {
        OtcAppData memory appData = abi.decode(state.variablePart.appData, (OtcAppData));
        return block.timestamp >= appData.deadline;
    }
    
    /// @notice Get app-specific data from state
    /// @param state Channel state
    /// @return appData Decoded OTC app data
    function getAppData(Types.State calldata state) 
        external 
        pure 
        returns (OtcAppData memory appData) 
    {
        return abi.decode(state.variablePart.appData, (OtcAppData));
    }
    
    /// @notice Calculate state hash
    /// @param state Channel state
    /// @return stateHash Hash of the state
    function hashState(Types.State calldata state) external pure returns (bytes32 stateHash) {
        return keccak256(abi.encode(state));
    }

    /*//////////////////////////////////////////////////////////////
                           INTERNAL FUNCTIONS
    //////////////////////////////////////////////////////////////*/
    
    /// @dev Check if fixed parts are equal
    function _isFixedPartEqual(
        Types.FixedPart calldata a,
        Types.FixedPart calldata b
    ) internal pure returns (bool) {
        if (a.chainId != b.chainId) return false;
        if (a.challengeDuration != b.challengeDuration) return false;
        if (a.appDefinition != b.appDefinition) return false;
        if (a.appData != b.appData) return false;
        
        if (a.participants.length != b.participants.length) return false;
        for (uint256 i = 0; i < a.participants.length; i++) {
            if (a.participants[i] != b.participants[i]) return false;
        }
        
        return true;
    }
    
    /// @dev Check if address is a participant
    function _isParticipant(address[] calldata participants, address addr) 
        internal 
        pure 
        returns (bool) 
    {
        for (uint256 i = 0; i < participants.length; i++) {
            if (participants[i] == addr) return true;
        }
        return false;
    }
}
