const { ethers } = require('ethers');

// Backend private key
const wallet1 = new ethers.Wallet('0xdb7dd729a0d151841ca036faf98cc378b539b5f3988a75ce15c283c1192cf21a');
console.log('Backend private key address:', wallet1.address);
console.log('Expected frontend address: 0x866342894AC9e6327f7ddE41960DCB75e57cC20D');
console.log('Match:', wallet1.address.toLowerCase() === '0x866342894AC9e6327f7ddE41960DCB75e57cC20D'.toLowerCase());
