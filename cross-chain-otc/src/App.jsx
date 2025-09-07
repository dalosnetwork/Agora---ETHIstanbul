import { useState, useEffect } from 'react'
import { ethers } from 'ethers'
import './App.css'

const CONTRACTS = {
  SEPOLIA: {
    WETH: "0x4e36a19BAD3E0eBbcAA5e3b7fDf5fCeAAbb96Fc5", // Your test WETH
    DAI: "0x3f8d7a0986d23B560d4e0054Abb392af7C0a5C21",  // Your test DAI 
    YELLOW_OTC: "0xF9620d37dCd8e7c64cDaBD8daEc21C2E72663bd4"
  },
  AMOY: {
    WETH: "0xeABA1a2c84BCf84E5Be60AA22f54c00f804318DA", // Your test WETH on Amoy
    DAI: "0xB035b9D1baC48DB3aD6945878896543aa477E112",  // Your test DAI on Amoy
    YELLOW_OTC: "0x74e9ccD25eF5b81f3237696d87820ebfAbce7A11"
  }
}

const CHAINS = {
  SEPOLIA: { id: 11155111, hex: "0xaa36a7", name: "Sepolia" },
  AMOY: { id: 80002, hex: "0x13882", name: "Amoy" }
}

const API_BASE = "http://localhost:8080/api/v1"

const ERC20_ABI = [
  "function approve(address spender, uint256 amount) external returns (bool)",
  "function balanceOf(address account) external view returns (uint256)"
]

function App() {
  const [walletAddress, setWalletAddress] = useState('')
  const [currentChain, setCurrentChain] = useState(null)
  const [provider, setProvider] = useState(null)
  const [signer, setSigner] = useState(null)
  const [deals, setDeals] = useState([])
  const [status, setStatus] = useState('')
  
  // Form states
  const [wethAmount, setWethAmount] = useState('1')
  const [daiAmount, setDaiAmount] = useState('2000')
  const [fillDealId, setFillDealId] = useState('')

  const showStatus = (message, isError = false) => {
    setStatus(message)
    // Don't auto-hide if it contains Deal ID
    if (!message.includes('Deal created')) {
      setTimeout(() => setStatus(''), 5000)
    }
  }

  const connectWallet = async () => {
    try {
      if (!window.ethereum) {
        alert("MetaMask not found!")
        return
      }

      const newProvider = new ethers.BrowserProvider(window.ethereum)
      await newProvider.send("eth_requestAccounts", [])
      const newSigner = await newProvider.getSigner()
      const address = await newSigner.getAddress()
      const network = await newProvider.getNetwork()
      
      setProvider(newProvider)
      setSigner(newSigner)
      setWalletAddress(address)
      setCurrentChain(network.chainId)
      
      showStatus("Wallet connected!")
    } catch (error) {
      showStatus("Failed to connect wallet: " + error.message, true)
    }
  }

  const switchToSepolia = async () => {
    try {
      await provider.send("wallet_switchEthereumChain", [{ chainId: CHAINS.SEPOLIA.hex }])
      
      // Get fresh signer after network switch
      const newSigner = await provider.getSigner()
      setSigner(newSigner)
      setCurrentChain(CHAINS.SEPOLIA.id)
      showStatus("Switched to Sepolia!")
    } catch (error) {
      showStatus("Failed to switch to Sepolia: " + error.message, true)
    }
  }

  const switchToAmoy = async () => {
    try {
      await provider.send("wallet_switchEthereumChain", [{ chainId: CHAINS.AMOY.hex }])
      
      // Get fresh signer after network switch
      const newSigner = await provider.getSigner()
      setSigner(newSigner)
      setCurrentChain(CHAINS.AMOY.id)
      showStatus("Switched to Amoy!")
    } catch (error) {
      console.log("Switch error:", error)
      
      // Check if it's a chain not added error (multiple possible codes)
      if (error.code === 4902 || error.code === 'UNKNOWN_ERROR' || error.message?.includes('Unrecognized chain ID')) {
        try {
          showStatus("Adding Amoy network...")
          
          // Add Amoy network
          await provider.send("wallet_addEthereumChain", [{
            chainId: CHAINS.AMOY.hex,
            chainName: "Polygon Amoy Testnet",
            nativeCurrency: { name: "POL", symbol: "POL", decimals: 18 },
            rpcUrls: ["https://polygon-amoy.drpc.org"],
            blockExplorerUrls: ["https://amoy.polygonscan.com/"]
          }])
          
          // Get fresh signer after adding network
          const newSigner = await provider.getSigner()
          setSigner(newSigner)
          setCurrentChain(CHAINS.AMOY.id)
          showStatus("✅ Added and switched to Amoy!")
        } catch (addError) {
          showStatus("Failed to add Amoy: " + addError.message, true)
        }
      } else {
        showStatus("Failed to switch to Amoy: " + error.message, true)
      }
    }
  }

  const createDeal = async () => {
    try {
      if (!wethAmount || !daiAmount) {
        alert("Please enter both amounts!")
        return
      }

      // FORCE SWITCH TO SEPOLIA FIRST
      showStatus("Step 1: Switching to Sepolia (Maker Chain)...")
      await provider.send('wallet_switchEthereumChain', [{ chainId: CHAINS.SEPOLIA.hex }])
      
      // Wait for network stabilization
      await new Promise(resolve => setTimeout(resolve, 1000))

      showStatus("Step 2: Creating deal on Sepolia...")

      // Completely refresh provider and signer for Sepolia
      const newProvider = new ethers.BrowserProvider(window.ethereum)
      const freshSigner = await newProvider.getSigner()
      setProvider(newProvider)
      setSigner(freshSigner)
      setCurrentChain(CHAINS.SEPOLIA.id)

      // Approve WETH on Sepolia
      const wethContract = new ethers.Contract(CONTRACTS.SEPOLIA.WETH, ERC20_ABI, freshSigner)
      const wethWei = ethers.parseEther(wethAmount)
      
      showStatus("Step 3: Approving WETH for escrow...")
      try {
        const approveTx = await wethContract.approve(CONTRACTS.SEPOLIA.YELLOW_OTC, wethWei, {
          gasLimit: 100000, // Manual gas limit
          gasPrice: ethers.parseUnits('20', 'gwei') // Reasonable gas price for Sepolia
        })
        await approveTx.wait()
        showStatus("✅ WETH approved for escrow!")
      } catch (gasError) {
        // Fallback for Sepolia
        console.log("WETH approve failed, retrying with higher gas:", gasError.message)
        const approveTx = await wethContract.approve(CONTRACTS.SEPOLIA.YELLOW_OTC, wethWei, {
          gasLimit: 150000,
          gasPrice: ethers.parseUnits('30', 'gwei')
        })
        await approveTx.wait()
        showStatus("✅ WETH approved for escrow! (retry)")
      }

      // Create deal via API using fresh signer address
      const freshAddress = await freshSigner.getAddress()
      const response = await fetch(`${API_BASE}/deals`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'X-User-Address': freshAddress
        },
        body: JSON.stringify({
          base_token: CONTRACTS.SEPOLIA.WETH,
          base_amount: wethWei.toString(),
          quote_token: CONTRACTS.AMOY.DAI,
          quote_amount: ethers.parseEther(daiAmount).toString(),
          maker_chain_id: CHAINS.SEPOLIA.id,
          taker_chain_id: CHAINS.AMOY.id,
          visibility: "PUBLIC",
          expiry_hours: 24
        })
      })

      const result = await response.json()
      
      if (result.success) {
        const dealId = result.data.id
        showStatus(`✅ Step 4: Deal created! ID: ${dealId}`)
        setFillDealId(dealId) // Auto-fill for easy copying
        loadDeals()
        
        // Show detailed notification
        alert(`🎉 CROSS-CHAIN DEAL CREATED!\n\nDeal ID: ${dealId}\n\n📋 Next Steps:\n1. Switch to Amoy (Taker Chain)\n2. Pay ${daiAmount} DAI (0.1% fee will be deducted)\n3. Receive ${wethAmount} WETH\n\n🔗 ERC-7824 cross-chain settlement ready!`)
      } else {
        showStatus(`❌ Failed: ${JSON.stringify(result.error)}`, true)
      }
    } catch (error) {
      showStatus("Failed to create deal: " + error.message, true)
    }
  }

  const fillDeal = async () => {
    try {
      if (!fillDealId) {
        alert("Please enter Deal ID!")
        return
      }

      // Get deal details first
      const dealResponse = await fetch(`${API_BASE}/deals/${fillDealId}`)
      const dealData = await dealResponse.json()
      
      if (!dealData.success) {
        throw new Error("Deal not found")
      }
      
      const deal = dealData.data

      // FORCE SWITCH TO AMOY FIRST
      showStatus("Step 1: Switching to Amoy (Taker Chain)...")
      await provider.send('wallet_switchEthereumChain', [{ chainId: CHAINS.AMOY.hex }])
      
      // Wait for network stabilization
      await new Promise(resolve => setTimeout(resolve, 1000))

      showStatus("Step 2: Preparing DAI payment on Amoy...")

      // Completely refresh provider and signer for Amoy
      const newProvider = new ethers.BrowserProvider(window.ethereum)
      const newSigner = await newProvider.getSigner()
      setProvider(newProvider)
      setSigner(newSigner)
      setCurrentChain(CHAINS.AMOY.id)
      
      // Show payment details
      const daiAmount = ethers.formatEther(deal.quote_amount)
      const fee = (parseFloat(daiAmount) * 0.001).toFixed(6) // 0.1% fee
      const netReceived = (parseFloat(daiAmount) - parseFloat(fee)).toFixed(6)
      
      showStatus(`Step 3: Approving ${daiAmount} DAI (fee: ${fee} DAI)...`)
      
      // Approve DAI on Amoy with manual gas limit
      const daiContract = new ethers.Contract(CONTRACTS.AMOY.DAI, ERC20_ABI, newSigner)
      
      try {
        const approveTx = await daiContract.approve(CONTRACTS.AMOY.YELLOW_OTC, deal.quote_amount, {
          gasLimit: 100000, // Manual gas limit to avoid estimation issues
          gasPrice: ethers.parseUnits('30', 'gwei') // Higher gas price for Amoy
        })
        await approveTx.wait()
        showStatus(`✅ ${daiAmount} DAI approved for payment!`)
      } catch (gasError) {
        // Fallback: try with higher gas limit
        console.log("First approve failed, trying with higher gas:", gasError.message)
        const approveTx = await daiContract.approve(CONTRACTS.AMOY.YELLOW_OTC, deal.quote_amount, {
          gasLimit: 200000, // Even higher gas limit
          gasPrice: ethers.parseUnits('50', 'gwei') // Higher gas price
        })
        await approveTx.wait()
        showStatus(`✅ ${daiAmount} DAI approved for payment! (retry)`)
      }

      // Call YellowOTC.fillOnTakerChain directly from frontend!
      showStatus("Step 4: Calling YellowOTC.fillOnTakerChain...")
      
      // Full YellowOTC ABI with all required functions
      const yellowOTCABI = [
        {
          "inputs": [{"name": "dealId", "type": "uint256"}],
          "name": "fillOnTakerChain",
          "outputs": [],
          "type": "function",
          "stateMutability": "nonpayable"
        },
        {
          "inputs": [{"name": "dealId", "type": "uint256"}],
          "name": "getDeal",
          "outputs": [{"name": "", "type": "tuple", "components": [
            {"name": "id", "type": "uint256"},
            {"name": "maker", "type": "address"},
            {"name": "baseToken", "type": "address"},
            {"name": "baseAmount", "type": "uint256"},
            {"name": "quoteToken", "type": "address"},
            {"name": "quoteAmount", "type": "uint256"}
          ]}],
          "type": "function",
          "stateMutability": "view"
        }
      ]
      
      const yellowOTCContract = new ethers.Contract(
        CONTRACTS.AMOY.YELLOW_OTC, 
        yellowOTCABI, 
        newSigner
      )
      
      // Use contract deal ID from backend (preferred) or fallback to nonce
      const contractDealID = deal.id_numeric || deal.nonce || 0
      const dealIdBigInt = BigInt(contractDealID)
      
      console.log("🔍 DEBUG FILL DETAILS:")
      console.log("- Deal object:", deal)
      console.log("- Deal nonce:", deal.nonce)
      console.log("- Contract deal ID:", deal.id_numeric)
      console.log("- Using deal ID:", contractDealID)
      console.log("- BigInt deal ID:", dealIdBigInt.toString())
      console.log("- YellowOTC contract:", CONTRACTS.AMOY.YELLOW_OTC)
      console.log("- Taker address:", await newSigner.getAddress())
      console.log("- Current network chain ID:", await newSigner.provider.getNetwork().then(n => n.chainId))
      
      showStatus(`Step 4: Checking deal ${dealIdBigInt} exists on Amoy...`)
      
      // First check if deal exists on contract
      try {
        const contractDeal = await yellowOTCContract.getDeal(dealIdBigInt)
        console.log("✅ Deal found on contract:", contractDeal)
        
        // Check if deal is empty (all zeros)
        if (contractDeal[1] === '0x0000000000000000000000000000000000000000') {
          console.log("⚠️ Deal exists but is empty, will auto-create...")
          throw new Error("Deal is empty")
        }
      } catch (getDealError) {
        console.error("❌ Deal not found on contract:", getDealError)
        alert(`❌ DEAL NOT FOUND!\n\nDeal ID ${dealIdBigInt} doesn't exist on Amoy YellowOTC contract.\n\nThis might mean:\n1. Wrong deal ID\n2. Deal not synced across chains\n3. Backend didn't save correct contract ID\n\nCheck browser console for full details!`)
        throw new Error(`Deal ${dealIdBigInt} not found on contract`)
      }
      
      showStatus(`Step 4: Filling deal ID ${dealIdBigInt} on Amoy...`)
      
      // Manual populate data for fillOnTakerChain function
      const functionData = yellowOTCContract.interface.encodeFunctionData("fillOnTakerChain", [dealIdBigInt])
      console.log("🔧 Function call data:", functionData)
      
      try {
        const fillTx = await yellowOTCContract.fillOnTakerChain(dealIdBigInt, {
          gasLimit: 500000, // Higher gas limit
          gasPrice: ethers.parseUnits('50', 'gwei')
        })
        
        console.log("✅ Fill transaction sent:", fillTx.hash)
        showStatus(`⏳ Waiting for transaction confirmation... TX: ${fillTx.hash}`)
        
        const receipt = await fillTx.wait()
        console.log("✅ Fill transaction confirmed:", receipt)
        
        showStatus("🎉 Step 5: Cross-chain trade completed!")
      } catch (fillError) {
        console.error("❌ FILL ERROR DETAILS:", fillError)
        console.error("- Error message:", fillError.message)
        console.error("- Error code:", fillError.code)
        console.error("- Error data:", fillError.data)
        console.error("- Error reason:", fillError.reason)
        
        // Show detailed error in alert
        alert(`❌ FILL FAILED!\n\nError: ${fillError.message}\n\nReason: ${fillError.reason || 'Unknown'}\n\nCode: ${fillError.code}\n\nData: ${JSON.stringify(fillError.data)}\n\nCheck browser console for full details!`)
        
        showStatus(`❌ Fill failed: ${fillError.message}`, true)
        throw fillError
      }
      loadDeals()
      setFillDealId('')
      
      // Show completion details
      alert(`🎉 CROSS-CHAIN TRADE COMPLETED!\n\n✅ Payment: ${daiAmount} DAI sent\n✅ Fee: ${fee} DAI deducted\n✅ Maker receives: ${netReceived} DAI\n\n🔄 Backend relayer will now trigger:\n→ Release ${ethers.formatEther(deal.base_amount)} WETH to you\n\n⚡ ERC-7824 settlement active!\n\nTx Hash: ${fillTx.hash}`)
    } catch (error) {
      showStatus("Failed to fill deal: " + error.message, true)
    }
  }

  const loadDeals = async () => {
    try {
      showStatus("Loading deals...")
      const response = await fetch(`${API_BASE}/deals`)
      
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${response.statusText}`)
      }
      
      const dealsData = await response.json()
      console.log("API Response:", dealsData) // Debug log
      
      // Handle wrapped response format
      const deals = dealsData.success && dealsData.data ? dealsData.data : []
      setDeals(Array.isArray(deals) ? deals : [])
      showStatus(`✅ Loaded ${Array.isArray(deals) ? deals.length : 0} deals`)
    } catch (error) {
      console.error("Load deals error:", error)
      showStatus("Failed to load deals: " + error.message, true)
      setDeals([])
    }
  }

  useEffect(() => {
    loadDeals()
  }, [])

  return (
    <div className="app">
      <h1>🌉 Cross-Chain OTC</h1>
      
      {status && (
        <div className="status">{status}</div>
      )}

      {/* Wallet Connection */}
      <div className="section">
        <h2>💼 Wallet</h2>
        {!walletAddress ? (
          <button onClick={connectWallet}>Connect MetaMask</button>
        ) : (
          <div className="wallet-info">
            <div>Address: {walletAddress.slice(0,6)}...{walletAddress.slice(-4)}</div>
            <div>Chain: {currentChain === CHAINS.SEPOLIA.id ? 'Sepolia' : currentChain === CHAINS.AMOY.id ? 'Amoy' : 'Unknown'}</div>
          </div>
        )}
      </div>

      {/* Create Deal */}
      <div className="section">
        <h2>📍 Create Deal (Sepolia → Amoy)</h2>
        <div className="form">
          <input
            type="number"
            placeholder="WETH Amount (you offer)"
            value={wethAmount}
            onChange={(e) => setWethAmount(e.target.value)}
            step="0.001"
          />
          <input
            type="number"
            placeholder="DAI Amount (you want)"
            value={daiAmount}
            onChange={(e) => setDaiAmount(e.target.value)}
            step="0.01"
          />
          <div className="info">
            <strong>🔄 Process:</strong><br/>
            1. Your {wethAmount} WETH will be escrowed on Sepolia<br/>
            2. Taker pays {daiAmount} DAI on Amoy (0.1% fee)<br/>
            3. You receive DAI, taker gets WETH
          </div>
          <div>
            <button onClick={createDeal} disabled={!walletAddress}>🔗 Create Cross-Chain Deal</button>
          </div>
        </div>
      </div>

      {/* Active Deals */}
      <div className="section">
        <h2>📋 Active Deals</h2>
        <button onClick={loadDeals}>Refresh</button>
        <div className="deals-list">
          {!deals || deals.length === 0 ? (
            <div>No active deals</div>
          ) : (
            deals.map(deal => (
              <div key={deal.id} className="deal-card">
                <div><strong>ID:</strong> {deal.id.slice(0,8)}...</div>
                <div><strong>Offer:</strong> {ethers.formatEther(deal.base_amount)} WETH → {ethers.formatEther(deal.quote_amount)} DAI</div>
                <div><strong>Status:</strong> {deal.status}</div>
                <div className="chains">
                  <span className="chain sepolia">Sepolia</span> → <span className="chain amoy">Amoy</span>
                </div>
                <button onClick={() => setFillDealId(deal.id)}>Select for Fill</button>
              </div>
            ))
          )}
        </div>
      </div>

      {/* Fill Deal */}
      <div className="section">
        <h2>🔄 Fill Deal (Amoy)</h2>
        <div className="form">
          <input
            type="text"
            placeholder="Deal ID"
            value={fillDealId}
            onChange={(e) => setFillDealId(e.target.value)}
          />
          <div className="info">
            <strong>⚡ Process:</strong><br/>
            1. Auto-switch to Amoy (Taker Chain)<br/>
            2. Pay DAI + 0.1% fee<br/>
            3. Receive WETH via ERC-7824 settlement
          </div>
          <div>
            <button onClick={fillDeal} disabled={!walletAddress || !fillDealId}>💰 Fill Cross-Chain Deal</button>
          </div>
        </div>
      </div>
    </div>
  )
}

export default App