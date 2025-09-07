const { ethers } = require('ethers');

// Backend private key
const privateKey = "0xdb7dd729a0d151841ca036faf98cc378b539b5f3988a75ce15c283c1192cf21a";

// Create wallet and get address
const wallet = new ethers.Wallet(privateKey);
console.log("Backend address:", wallet.address);

// Frontend'ten kullandığın address (deployment'lardan)
console.log("Expected maker address: 0x866342894AC9e6327f7ddE41960DCB75e57cC20D");
