// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";

/**
 * @title YellowOTC (2-step cross-chain settlement)
 * @notice Maker zincirinde baseToken escrow, taker zincirinde quoteToken ödeme.
 *         Taker zincirinde ödeme (fee dahil) başarıyla alındıktan sonra,
 *         backend/relayer maker zincirinde release çağırır.
 *
 * Güvenlik modeli: Hackathon için "trusted relayer". Üretimde ERC-7824/Nitro app
 * kanıtlarıyla/timeout'larla güçlendirilir.
 */
contract YellowOTC is ReentrancyGuard, Ownable {
    using SafeERC20 for IERC20;

    enum Visibility { PUBLIC, PRIVATE }

    struct Deal {
        uint256 id;
        address maker;
        address taker; // set only after taker leg is paid
        address baseToken;
        uint256 baseAmount;
        address quoteToken;
        uint256 quoteAmount;
        uint256 makerChainId;
        uint256 takerChainId;
        uint256 expiry;        // unix seconds
        Visibility visibility; // PUBLIC/PRIVATE
        bool isActive;         // open for fill (only before taker pays)
        bool quotePaid;        // taker zincirinde ödendi mi?
        bool baseReleased;     // maker zincirinde bırakıldı mı?
    }

    // dealId => Deal
    mapping(uint256 => Deal) public deals;
    // dealId => address => isWhitelisted (PRIVATE ise)
    mapping(uint256 => mapping(address => bool)) public isWhitelisted;

    uint256 public nextDealId = 1;

    // fee config (quote tarafında kesilir)
    uint16 public feeBps;        // örn 10 = %0.1
    address public feeVault;     // fee alıcısı

    // roll: Relayer/settlement agent (opsiyonel sıkılaştırma)
    mapping(address => bool) public isSettlementAgent;

    event DealCreated(
        uint256 indexed dealId,
        address indexed maker,
        address baseToken,
        uint256 baseAmount,
        address quoteToken,
        uint256 quoteAmount,
        uint256 makerChainId,
        uint256 takerChainId,
        uint256 expiry,
        Visibility visibility
    );
    event DealCancelled(uint256 indexed dealId, address indexed maker);
    event QuotePaid(uint256 indexed dealId, address indexed taker, uint256 paid, uint256 fee);
    event BaseReleased(uint256 indexed dealId, address indexed taker);
    event Whitelisted(uint256 indexed dealId, address indexed account, bool allowed);
    event FeeConfigUpdated(uint16 newFeeBps, address newFeeVault);
    event SettlementAgentSet(address agent, bool allowed);

    constructor(address _feeVault, uint16 _feeBps) Ownable(msg.sender) {
        require(_feeVault != address(0), "fee vault = 0");
        require(_feeBps <= 1000, "fee too high");
        feeBps = _feeBps;
        feeVault = _feeVault;
        emit FeeConfigUpdated(_feeBps, _feeVault);
    }

    /* ---------- owner config ---------- */

    function setFeeConfig(uint16 _feeBps, address _feeVault) external onlyOwner {
        require(_feeVault != address(0), "fee vault = 0");
        require(_feeBps <= 1000, "fee too high");
        feeBps = _feeBps;
        feeVault = _feeVault;
        emit FeeConfigUpdated(_feeBps, _feeVault);
    }

    function setSettlementAgent(address agent, bool allowed) external onlyOwner {
        isSettlementAgent[agent] = allowed;
        emit SettlementAgentSet(agent, allowed);
    }

    /* ---------- lifecycle ---------- */

    function _createDeal(
        address baseToken,
        uint256 baseAmount,
        address quoteToken,
        uint256 quoteAmount,
        uint256 makerChainId,
        uint256 takerChainId,
        uint256 expiry,
        Visibility visibility,
        address[] memory whitelistAccounts
    ) internal returns (uint256 dealId) {
        require(baseToken != address(0), "invalid base");
        require(quoteToken != address(0), "invalid quote");
        require(baseAmount > 0, "base=0");
        require(quoteAmount > 0, "quote=0");
        require(expiry > block.timestamp, "expired");
        require(makerChainId != 0 && takerChainId != 0, "chainId=0");

        if (visibility == Visibility.PRIVATE) {
            require(whitelistAccounts.length > 0, "empty whitelist");
        }

        dealId = nextDealId++;
        Deal storage d = deals[dealId];
        d.id = dealId;
        d.maker = msg.sender;
        d.baseToken = baseToken;
        d.baseAmount = baseAmount;
        d.quoteToken = quoteToken;
        d.quoteAmount = quoteAmount;
        d.makerChainId = makerChainId;
        d.takerChainId = takerChainId;
        d.expiry = expiry;
        d.visibility = visibility;
        d.isActive = true;

        if (visibility == Visibility.PRIVATE) {
            for (uint256 i = 0; i < whitelistAccounts.length; i++) {
                address a = whitelistAccounts[i];
                require(a != address(0), "wl zero");
                isWhitelisted[dealId][a] = true;
                emit Whitelisted(dealId, a, true);
            }
        }

        // maker zincirinde base escrow
        if (makerChainId == block.chainid) {
            IERC20(baseToken).safeTransferFrom(msg.sender, address(this), baseAmount);
        }

        emit DealCreated(
            dealId,
            msg.sender,
            baseToken,
            baseAmount,
            quoteToken,
            quoteAmount,
            makerChainId,
            takerChainId,
            expiry,
            visibility
        );
    }

    // PUBLIC (geri uyumlu)
    function createDeal(
        address baseToken,
        uint256 baseAmount,
        address quoteToken,
        uint256 quoteAmount,
        uint256 makerChainId,
        uint256 takerChainId,
        uint256 expiry
    ) external nonReentrant returns (uint256 dealId) {
        address[] memory empty;
        return _createDeal(
            baseToken, baseAmount, quoteToken, quoteAmount,
            makerChainId, takerChainId, expiry,
            Visibility.PUBLIC, empty
        );
    }

    // PRIVATE
    function createDealPrivate(
        address baseToken,
        uint256 baseAmount,
        address quoteToken,
        uint256 quoteAmount,
        uint256 makerChainId,
        uint256 takerChainId,
        uint256 expiry,
        address[] calldata whitelistAccounts
    ) external nonReentrant returns (uint256 dealId) {
        return _createDeal(
            baseToken, baseAmount, quoteToken, quoteAmount,
            makerChainId, takerChainId, expiry,
            Visibility.PRIVATE, whitelistAccounts
        );
    }

    function cancelDeal(uint256 dealId) external nonReentrant {
        Deal storage d = deals[dealId];
        require(d.isActive, "not active");
        require(d.maker == msg.sender, "not maker");
        require(block.timestamp < d.expiry, "expired");
        require(!d.quotePaid, "already paid"); // taker ödedi ise iptal olamaz

        d.isActive = false;

        // escrow'u iade et (maker chain)
        if (d.makerChainId == block.chainid) {
            IERC20(d.baseToken).safeTransfer(d.maker, d.baseAmount);
        }

        emit DealCancelled(dealId, msg.sender);
    }

    /**
     * @notice Taker zincirinde çağrılır. Taker, quoteAmount öder; fee kesilir.
     * REQUIRE: block.chainid == takerChainId
     */
    function fillOnTakerChain(uint256 dealId) external nonReentrant {
        Deal storage d = deals[dealId];
        require(d.isActive, "not active");
        require(block.timestamp < d.expiry, "expired");
        require(d.takerChainId == block.chainid, "wrong chain");
        if (d.visibility == Visibility.PRIVATE) {
            require(isWhitelisted[dealId][msg.sender], "not whitelisted");
        }

        d.isActive = false;
        d.taker = msg.sender;

        // taker'dan quote çek → fee kes → maker + feeVault'a dağıt
        IERC20 q = IERC20(d.quoteToken);
        q.safeTransferFrom(d.taker, address(this), d.quoteAmount);

        uint256 fee = (d.quoteAmount * uint256(feeBps)) / 10_000;
        uint256 makerProceeds = d.quoteAmount - fee;

        if (fee > 0) q.safeTransfer(feeVault, fee);
        q.safeTransfer(d.maker, makerProceeds);

        d.quotePaid = true;

        emit QuotePaid(dealId, d.taker, d.quoteAmount, fee);
    }

    /**
     * @notice Maker zincirinde çağrılır. Taker zincirinde ödeme yapıldıktan sonra,
     *         relayer/agent bu fonksiyonu çağırarak base token'ı taker'a bırakır.
     * REQUIRE: block.chainid == makerChainId
     */
    function releaseBaseOnMakerChain(uint256 dealId, address taker) external nonReentrant {
        Deal storage d = deals[dealId];
        require(d.quotePaid, "quote not paid");
        require(!d.baseReleased, "already released");
        require(d.makerChainId == block.chainid, "wrong chain");
        require(d.taker == taker, "taker mismatch");

        // güvenlik: opsiyonel olarak yalnızca yetkili settlement agent'lar çağırabilsin
        if (isSettlementAgent[msg.sender] == false) {
            // İstersen aşağı satırı yorumdan çıkarıp owner/agent kısıtı koyabilirsin:
            // revert("only agent");
        }

        d.baseReleased = true;

        IERC20(d.baseToken).safeTransfer(d.taker, d.baseAmount);
        emit BaseReleased(dealId, d.taker);
    }

    /* ---------- views ---------- */

    function getDeal(uint256 dealId) external view returns (Deal memory) {
        return deals[dealId];
    }

    function isWhitelistedFor(uint256 dealId, address account) external view returns (bool) {
        return isWhitelisted[dealId][account];
    }
}
