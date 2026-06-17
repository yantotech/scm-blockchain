// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

/**
 * @title SCMContract
 * @dev Smart Contract untuk Supply Chain Management dengan konsep:
 * - Single Active Producer
 * - Device Binding untuk validasi Distributor
 * - Minimalist Data (Nama Produk + Lokasi)
 * - Kompatibel dengan Legacy Pipeline (Tanpa viaIR)
 */
contract SCMContract {
    
    //   STATE VARIABLES  
    
    address public activeProducer;
    
    struct LocationRecord {
        int256 latitude;      // Latitude × 1e8 untuk presisi desimal
        int256 longitude;     // Longitude × 1e8 untuk presisi desimal
        uint256 timestamp;
        string distributorId;
    }
    
    struct Product {
        string productId;
        string productName;
        string producerId;
        int256 originLat;     // Origin Latitude × 1e8
        int256 originLon;     // Origin Longitude × 1e8
        string currentDistributorId;
        bytes32 currentDeviceHash;
        LocationRecord[] history;
        bool exists;
    }
    
    // Mapping untuk menyimpan produk
    mapping(string => Product) public products;
    
    // Mapping untuk menyimpan perangkat yang terikat dengan distributor
    mapping(string => bytes32) public distributorDevices;

    // Mapping dan daftar distributor untuk mencatat akun distributor on-chain
    mapping(string => address) public distributorAddresses;
    string[] public distributorIds;

    // Mapping dan daftar producer yang terdaftar on-chain
    mapping(address => bool) public registeredProducers;
    address[] public producerList;
    
    // Array untuk tracking semua product IDs
    string[] public productIds;
    
    //   EVENTS  
    
    event ProductRegistered(
        string indexed productId,
        string productName,
        string producerId,
        int256 originLat,
        int256 originLon,
        uint256 timestamp
    );
    
    event LocationUpdated(
        string indexed productId,
        int256 latitude,
        int256 longitude,
        uint256 timestamp,
        string distributorId
    );
    
    event DeviceBinding(
        string indexed distributorId,
        bytes32 newDeviceHash,
        uint256 timestamp
    );

    event ProducerRegistered(
        address indexed producerAddress,
        uint256 timestamp
    );

    event DistributorRegistered(
        string indexed distributorId,
        address indexed distributorAddress,
        uint256 timestamp
    );
    
    event ProducerTransferred(
        address indexed oldProducer,
        address indexed newProducer,
        uint256 timestamp
    );
    
    //   MODIFIERS  
    
    modifier onlyProducer() {
        require(msg.sender == activeProducer, "Only active producer can call this function");
        _;
    }
    
    //   CONSTRUCTOR  
    
    constructor() {
        activeProducer = msg.sender;
        registeredProducers[msg.sender] = true;
        producerList.push(msg.sender);
        emit ProducerRegistered(msg.sender, block.timestamp);
    }
    
    //   PRODUCER MANAGEMENT  
    
    /**
     * @dev Pindahkan peran produsen ke alamat baru (Tahap 1.5)
     * @param newProducer Alamat produsen baru
     */
    function transferProducerRole(address newProducer) external onlyProducer {
        require(newProducer != address(0), "Invalid producer address");
        require(newProducer != activeProducer, "New producer must be different");
        
        address oldProducer = activeProducer;
        activeProducer = newProducer;
        
        if (!registeredProducers[newProducer]) {
            registeredProducers[newProducer] = true;
            producerList.push(newProducer);
            emit ProducerRegistered(newProducer, block.timestamp);
        }
        
        emit ProducerTransferred(oldProducer, newProducer, block.timestamp);
    }

    function registerProducerAccount(address producerAddress) external onlyProducer {
        require(producerAddress != address(0), "Invalid producer address");
        require(!registeredProducers[producerAddress], "Producer already registered");

        registeredProducers[producerAddress] = true;
        producerList.push(producerAddress);
        emit ProducerRegistered(producerAddress, block.timestamp);
    }

    function transferProducerToDistributor(string memory distributorId) external onlyProducer {
        address distributorAddress = distributorAddresses[distributorId];
        require(distributorAddress != address(0), "Distributor not registered");
        require(distributorAddress != activeProducer, "New producer must be different");

        address oldProducer = activeProducer;
        activeProducer = distributorAddress;
        
        if (!registeredProducers[distributorAddress]) {
            registeredProducers[distributorAddress] = true;
            producerList.push(distributorAddress);
            emit ProducerRegistered(distributorAddress, block.timestamp);
        }

        emit ProducerTransferred(oldProducer, distributorAddress, block.timestamp);
    }
    
    //   PRODUCT MANAGEMENT  
    
    /**
     * @dev Registrasi produk baru - Titik Nol (Tahap 2)
     * @param productId ID unik produk
     * @param productName Nama produk
     * @param producerId ID produsen
     * @param originLat Latitude asal (× 1e8)
     * @param originLon Longitude asal (× 1e8)
     */
    function registerProduct(
        string memory productId,
        string memory productName,
        string memory producerId,
        int256 originLat,
        int256 originLon
    ) external onlyProducer {
        require(bytes(productId).length > 0, "Product ID cannot be empty");
        require(!products[productId].exists, "Product already exists");
        
        Product storage newProduct = products[productId];
        newProduct.productId = productId;
        newProduct.productName = productName;
        newProduct.producerId = producerId;
        newProduct.originLat = originLat;
        newProduct.originLon = originLon;
        newProduct.currentDistributorId = producerId;
        newProduct.currentDeviceHash = bytes32(0);
        newProduct.exists = true;
        
        productIds.push(productId);
        
        emit ProductRegistered(
            productId,
            productName,
            producerId,
            originLat,
            originLon,
            block.timestamp
        );
    }
    
    //   DEVICE BINDING  
    
    /**
     * @dev Registrasi distributor baru ke blockchain
     * Hanya bisa dipanggil oleh producer untuk keamanan
     * @param distributorId ID distributor
     * @param distributorAddress Alamat wallet distributor
     */
    function registerDistributor(
        string memory distributorId,
        address distributorAddress
    ) external onlyProducer {
        require(bytes(distributorId).length > 0, "Distributor ID cannot be empty");
        require(distributorAddress != address(0), "Invalid distributor address");
        require(distributorAddresses[distributorId] == address(0), "Distributor already registered");

        distributorAddresses[distributorId] = distributorAddress;
        distributorIds.push(distributorId);

        emit DistributorRegistered(distributorId, distributorAddress, block.timestamp);
    }

    function updateDistributorDevice(
        string memory distributorId,
        bytes32 newDeviceHash
    ) external onlyProducer {
        require(bytes(distributorId).length > 0, "Distributor ID cannot be empty");
        require(newDeviceHash != bytes32(0), "Device hash cannot be zero");
        
        distributorDevices[distributorId] = newDeviceHash;
        
        emit DeviceBinding(distributorId, newDeviceHash, block.timestamp);
    }
    
    //   LOCATION TRACKING  
    
    /**
     * @dev Update lokasi produk saat distributor scan QR (Tahap 4)
     * Validasi device hash untuk mencegah pemalsuan lokasi
     * @param productId ID produk
     * @param latitude Latitude baru (× 1e8)
     * @param longitude Longitude baru (× 1e8)
     * @param timestamp Timestamp pengiriman
     * @param distributorId ID distributor yang melakukan scan
     * @param deviceHash Hash perangkat yang melakukan scan
     */
    function updateLocation(
        string memory productId,
        int256 latitude,
        int256 longitude,
        uint256 timestamp,
        string memory distributorId,
        bytes32 deviceHash
    ) external onlyProducer {
        require(products[productId].exists, "Product does not exist");
        require(bytes(distributorId).length > 0, "Distributor ID cannot be empty");
        
        // Validasi device hash — KRITIS untuk mencegah pemalsuan lokasi
        bytes32 storedDeviceHash = distributorDevices[distributorId];
        require(
            storedDeviceHash != bytes32(0) && storedDeviceHash == deviceHash,
            "Device hash mismatch or device not registered"
        );
        
        // Tambahkan record lokasi baru ke history
        products[productId].history.push(LocationRecord({
            latitude: latitude,
            longitude: longitude,
            timestamp: timestamp,
            distributorId: distributorId
        }));
        
        // Update distributor saat ini
        products[productId].currentDistributorId = distributorId;
        products[productId].currentDeviceHash = deviceHash;
        
        emit LocationUpdated(
            productId,
            latitude,
            longitude,
            timestamp,
            distributorId
        );
    }
    
    //   READ FUNCTIONS (Tahap 5)  
    
    /**
     * @dev Baca riwayat lengkap produk
     * Dikonsumsi oleh Frontend Web3 (Read-Only, tanpa gas fee)
     * Frontend harus membagi latitude/longitude dengan 1e8 untuk mendapat nilai GPS asli
     * DIUBAH: Mengembalikan array terpisah agar lolos kompilasi tanpa viaIR
     */
    function getProductHistory(string memory productId) 
        external 
        view 
        returns (
            string memory productName,
            string memory producerId,
            int256 originLat,
            int256 originLon,
            string memory currentDistributorId,
            int256[] memory historyLats,
            int256[] memory historyLons,
            uint256[] memory historyTimestamps,
            string[] memory historyDistributors
        ) 
    {
        require(products[productId].exists, "Product does not exist");
        
        Product storage product = products[productId];
        uint256 historyCount = product.history.length;
        
        // Inisialisasi array untuk menampung data history
        int256[] memory lats = new int256[](historyCount);
        int256[] memory lons = new int256[](historyCount);
        uint256[] memory times = new uint256[](historyCount);
        string[] memory dists = new string[](historyCount);
        
        // Memecah struct dari storage dan memindahkannya ke array memory
        for(uint256 i = 0; i < historyCount; i++) {
            lats[i] = product.history[i].latitude;
            lons[i] = product.history[i].longitude;
            times[i] = product.history[i].timestamp;
            dists[i] = product.history[i].distributorId;
        }
        
        return (
            product.productName,
            product.producerId,
            product.originLat,
            product.originLon,
            product.currentDistributorId,
            lats,
            lons,
            times,
            dists
        );
    }
    
    /**
     * @dev Cek apakah produk sudah terdaftar
     * @param productId ID produk
     * @return bool True jika produk exists
     */
    function productExists(string memory productId) external view returns (bool) {
        return products[productId].exists;
    }
    
    /**
     * @dev Dapatkan total jumlah produk yang terdaftar
     * @return uint256 Total produk
     */
    function getTotalProducts() external view returns (uint256) {
        return productIds.length;
    }
    
    /**
     * @dev Dapatkan product ID berdasarkan index
     * @param index Index array
     * @return string Product ID
     */
    function getProductIdByIndex(uint256 index) external view returns (string memory) {
        require(index < productIds.length, "Index out of bounds");
        return productIds[index];
    }
    
    /**
     * @dev Cek device hash dari distributor
     * @param distributorId ID distributor
     * @return bytes32 Hash perangkat yang terdaftar
     */
    function getDistributorDevice(string memory distributorId) external view returns (bytes32) {
        return distributorDevices[distributorId];
    }
    
    /**
     * @dev Dapatkan info dasar produk tanpa history (lebih ringan untuk listing)
     * @param productId ID produk
     */
    function getProductBasicInfo(string memory productId) 
        external 
        view 
        returns (
            string memory productName,
            string memory producerId,
            int256 originLat,
            int256 originLon,
            string memory currentDistributorId,
            uint256 totalLocationRecords
        ) 
    {
        require(products[productId].exists, "Product does not exist");
        
        Product storage product = products[productId];
        
        return (
            product.productName,
            product.producerId,
            product.originLat,
            product.originLon,
            product.currentDistributorId,
            product.history.length
        );
    }
}