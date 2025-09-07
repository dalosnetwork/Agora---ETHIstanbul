// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";

contract SimpleOTC {
    using SafeERC20 for IERC20;
    
    struct Deal {
        uint256 id;
        address maker;
        address taker;
        address baseToken;
        uint256 baseAmount;
        address quoteToken;
        uint256 quoteAmount;
        uint256 expiry;
        bool isActive;
    }
    
    mapping(uint256 => Deal) public deals;
    uint256 public nextDealId = 1;
    
    event DealCreated(uint256 indexed dealId, address indexed maker);
    event DealFilled(uint256 indexed dealId, address indexed taker);
    event DealCancelled(uint256 indexed dealId);
    
    function createDeal(
        address baseToken,
        uint256 baseAmount,
        address quoteToken,
        uint256 quoteAmount,
        uint256 expiry
    ) external returns (uint256 dealId) {
        require(baseToken != address(0), "Invalid base token");
        require(quoteToken != address(0), "Invalid quote token");
        require(baseAmount > 0, "Invalid base amount");
        require(quoteAmount > 0, "Invalid quote amount");
        require(expiry > block.timestamp, "Invalid expiry");
        
        dealId = nextDealId++;
        
        deals[dealId] = Deal({
            id: dealId,
            maker: msg.sender,
            taker: address(0),
            baseToken: baseToken,
            baseAmount: baseAmount,
            quoteToken: quoteToken,
            quoteAmount: quoteAmount,
            expiry: expiry,
            isActive: true
        });
        
        // Lock maker's tokens
        IERC20(baseToken).safeTransferFrom(msg.sender, address(this), baseAmount);
        
        emit DealCreated(dealId, msg.sender);
    }
    
    function fillDeal(uint256 dealId) external {
        Deal storage deal = deals[dealId];
        require(deal.isActive, "Deal not active");
        require(deal.taker == address(0), "Deal already filled");
        require(block.timestamp < deal.expiry, "Deal expired");
        require(msg.sender != deal.maker, "Cannot fill own deal");
        
        deal.taker = msg.sender;
        deal.isActive = false;
        
        // Transfer tokens
        IERC20(deal.quoteToken).safeTransferFrom(msg.sender, deal.maker, deal.quoteAmount);
        IERC20(deal.baseToken).safeTransfer(msg.sender, deal.baseAmount);
        
        emit DealFilled(dealId, msg.sender);
    }
    
    function cancelDeal(uint256 dealId) external {
        Deal storage deal = deals[dealId];
        require(deal.maker == msg.sender, "Not deal maker");
        require(deal.isActive, "Deal not active");
        require(deal.taker == address(0), "Deal already filled");
        
        deal.isActive = false;
        
        // Return tokens to maker
        IERC20(deal.baseToken).safeTransfer(deal.maker, deal.baseAmount);
        
        emit DealCancelled(dealId);
    }
    
    function getDeal(uint256 dealId) external view returns (Deal memory) {
        return deals[dealId];
    }
}
