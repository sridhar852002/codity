/**
 * Sample JavaScript file for testing Function Extractor
 * Demonstrates various JavaScript constructs including functions, classes, and imports.
 */

const fs = require('fs');
const path = require('path');

// Regular function
function readFile(filename) {
    try {
        return fs.readFileSync(filename, 'utf8');
    } catch (error) {
        console.error(`Error reading file ${filename}:`, error);
        return null;
    }
}

// Arrow function
const writeFile = (filename, content) => {
    try {
        fs.writeFileSync(filename, content, 'utf8');
        return true;
    } catch (error) {
        console.error(`Error writing file ${filename}:`, error);
        return false;
    }
};

// Class definition
class FileManager {
    constructor(basePath) {
        this.basePath = basePath;
    }
    
    getFullPath(filename) {
        return path.join(this.basePath, filename);
    }
    
    async readFileAsync(filename) {
        return new Promise((resolve, reject) => {
            fs.readFile(this.getFullPath(filename), 'utf8', (err, data) => {
                if (err) reject(err);
                else resolve(data);
            });
        });
    }
    
    listFiles() {
        try {
            return fs.readdirSync(this.basePath);
        } catch (error) {
            console.error('Error listing files:', error);
            return [];
        }
    }
}

// Object with methods
const utils = {
    formatDate: function(date) {
        return date.toISOString().split('T')[0];
    },
    
    formatTime: (date) => {
        return date.toTimeString().split(' ')[0];
    },
    
    parseJSON: function(jsonString) {
        try {
            return JSON.parse(jsonString);
        } catch (error) {
            console.error('Error parsing JSON:', error);
            return null;
        }
    }
};

// Export functions
module.exports = {
    readFile,
    writeFile,
    FileManager,
    utils
};

// ES6 export (if using modules)
export function exportedFunction() {
    return "This is an exported function";
}

export const exportedConstant = "This is an exported constant";

export default class DefaultExport {
    constructor() {
        this.value = 42;
    }
    
    getValue() {
        return this.value;
    }
}
