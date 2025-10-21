const fs = require('fs');
const path = require('path');

const sourcePath = path.resolve(__dirname, '../.env');
const destPath = path.resolve(__dirname, '../frontend/.env');

if (!fs.existsSync(sourcePath)) {
    console.error(`❌ .env file not found at ${sourcePath}`);
    process.exit(1);
}

try {
    fs.copyFileSync(sourcePath, destPath);
    console.log(`✅ .env copied to ${destPath}`);
} catch (err) {
    console.error(`❌ Failed to copy .env: ${err.message}`);
    process.exit(1);
}
