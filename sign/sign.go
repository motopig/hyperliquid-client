package sign

import (
	"bytes"
	"crypto/ecdsa"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"reflect"
	"strings"

	utils "github.com/motopig/hyperliquid_client/utils"

	"github.com/0xVanfer/ethaddr"
	"github.com/denrianweiss/dydxgo/signer"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
	"github.com/ugorji/go/codec"
)

// BuildUsdClassSendSig
// UsdClassTransfer 专用usdc现货和合约 互相转账签名
func BuildUsdClassSendSig(message interface{}, cryptoSigner signer.CryptoSigner) interface{} {
	var messageTypes interface{} = map[string]interface{}{
		"HyperliquidTransaction:UsdClassTransfer": []interface{}{map[string]interface{}{
			"name": "hyperliquidChain",
			"type": "string",
		}, map[string]interface{}{
			"name": "amount",
			"type": "string",
		}, map[string]interface{}{
			"name": "toPerp",
			"type": "bool",
		}, map[string]interface{}{
			"name": "nonce",
			"type": "uint64",
		}},
	}
	return SignUserSignedAction(messageTypes, message, cryptoSigner)
}

//———————————————————————————————————————————————
// BuildWithdraw3Sig 提款请求签名
// 为 “Initiate a withdrawal request” (type = "withdraw3") 构造 EIP-712 签名
//———————————————————————————————————————————————

func BuildWithdraw3Sig(message interface{}, cryptoSigner signer.CryptoSigner) interface{} {
	var messageTypes interface{} = map[string]interface{}{
		"HyperliquidTransaction:Withdraw": []interface{}{map[string]interface{}{
			"name": "hyperliquidChain",
			"type": "string",
		}, map[string]interface{}{
			"name": "destination",
			"type": "string",
		}, map[string]interface{}{
			"name": "amount",
			"type": "string",
		}, map[string]interface{}{
			"name": "time",
			"type": "uint64",
		}},
	}

	// 2. 调用通用的 EIP-712 签名封装
	return SignUserSignedAction(messageTypes, message, cryptoSigner)
}

func SignUserSignedAction(messageTypes interface{}, message interface{}, cryptoSigner signer.CryptoSigner) interface{} {
	var zeroAddress interface{} = ethaddr.ZEROAddress
	var chainId interface{} = 421614
	var domain interface{} = map[string]interface{}{
		"chainId":           chainId,
		"name":              "HyperliquidSignTransaction",
		"verifyingContract": zeroAddress,
		"version":           "1",
	}
	var msg interface{} = EthEncodeStructuredData(domain, messageTypes, message)
	var signature interface{} = SignMessage(msg, cryptoSigner)

	return signature
}

func EthEncodeStructuredData(domain2 interface{}, messageTypes2 interface{}, messageData2 interface{}) []uint8 {
	domain := domain2.(map[string]interface{})
	messageTypes := messageTypes2.(map[string]interface{})
	messageData := messageData2.(map[string]interface{})
	val, ok := messageData["nonce"]
	if ok {
		// messageData["nonce"] = uint64(val.(int64))
		messageData["nonce"] = (*math.HexOrDecimal256)(big.NewInt(val.(int64)))
	}

	val, ok = messageData["time"]
	if ok {
		// messageData["time"] = uint64(val.(int64))
		messageData["time"] = (*math.HexOrDecimal256)(big.NewInt(val.(int64)))
	}
	var defVal interface{} = nil
	domainTyped := apitypes.TypedDataDomain{
		Name:              SafeString(domain, "name", "").(string),
		Version:           SafeString(domain, "version", "").(string),
		ChainId:           (*math.HexOrDecimal256)(big.NewInt(utils.SafeInteger(domain, "chainId", defVal).(int64))),
		VerifyingContract: SafeString(domain, "verifyingContract", "").(string),
	}

	messageTypesTyped := map[string][]apitypes.Type{}

	primaryType := "" // check this what is the primary type
	for key, value := range messageTypes {
		primaryType = key
		types := value.([]interface{})
		messageTypesTyped[key] = make([]apitypes.Type, len(types))
		for i, type_ := range types {
			typeMap := type_.(map[string]interface{})
			messageTypesTyped[key][i] = apitypes.Type{
				Name: typeMap["name"].(string),
				Type: typeMap["type"].(string),
			}
		}
	}

	hexData, err := ethEncodeStructuredData(primaryType, domainTyped, messageTypesTyped, messageData)
	if err != nil {
		log.Printf("Error encoding data: %v; binary: %x", err, hexData)
		panic(err)
	}
	return base16ToBinary(hexData)
}

func SafeString(obj interface{}, key interface{}, defaultValue ...interface{}) interface{} {
	var defVal interface{} = nil
	if len(defaultValue) > 0 {
		defVal = defaultValue[0]
	}
	return utils.SafeString(obj, key, defVal)
}

func ethEncodeStructuredData(primaryType string, domain apitypes.TypedDataDomain, messageTypes map[string][]apitypes.Type, messageData map[string]interface{}) (string, error) {
	var domainTypesList []apitypes.Type = []apitypes.Type{
		{Name: "name", Type: "string"},
		{Name: "version", Type: "string"},
		{Name: "chainId", Type: "uint256"},
		{Name: "verifyingContract", Type: "address"},
		// {Name: "salt", Type: "bytes32"},
	}

	messageTypes["EIP712Domain"] = domainTypesList

	typedData := apitypes.TypedData{
		Domain:      domain,
		Types:       messageTypes,
		PrimaryType: primaryType, // Set this to the primary type used in the message
		Message:     messageData,
	}

	encodedDomain, err := typedData.HashStruct("EIP712Domain", domain.Map())
	if err != nil {
		return "", err
	}

	encodedData, err := typedData.HashStruct(typedData.PrimaryType, typedData.Message)
	if err != nil {
		return "", err
	}

	domainHex := hexutil.Encode(encodedDomain) // comes with 0x, remove
	domainHex = strings.TrimPrefix(domainHex, "0x")
	dataHex := hexutil.Encode(encodedData)
	dataHex = strings.TrimPrefix(dataHex, "0x")

	encodedHex := "1901" + domainHex + dataHex
	return encodedHex, nil
}

func base16ToBinary(str interface{}) []byte {
	hexStr := str.(string)
	bytes, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil
	}
	return bytes
}

func SignHash(hash interface{}, cryptoSigner signer.CryptoSigner) interface{} {

	toString := utils.Slice(hash, utils.OpNeg(64), nil)
	toBytes, ok := utils.HexToBytes(toString)
	if !ok {
		return nil
	}

	// 签名哈希
	sig, err := cryptoSigner(toBytes)
	if err != nil {
		return nil
	}

	if len(sig) != 65 {
		return nil
	}

	// 解析 r, s, v
	r := new(big.Int).SetBytes(sig[:32])
	s := new(big.Int).SetBytes(sig[32:64])
	v := int(sig[64])

	// Enforce low-S 签名规范
	s = utils.EnforceLowS(s)

	// 格式化结果
	res := map[string]interface{}{
		"r": fmt.Sprintf("0x%x", r),
		"s": fmt.Sprintf("0x%x", s),
		"v": 27 + v,
	}
	log.Printf("signature result: %v", res)
	return res
}

func SignMessage(message interface{}, cryptoSinger signer.CryptoSigner) interface{} {

	hashMessage := HashMessage(message)
	hash := SignHash(hashMessage, cryptoSinger)

	return hash
}

func HashMessage(message interface{}) interface{} {
	return utils.Add("0x", utils.ExchangeHash(message, utils.Keccak, "hex"))
}

func Sum(args ...interface{}) interface{} {
	var res interface{} = 0.0
	for _, arg := range args {
		res = sumValues(res, arg)
	}
	return res
}

func sumValues(a, b interface{}) interface{} {
	return utils.Add(a, b)
}

func SignL1Action(action interface{}, nonce uint64, cryptoSigner signer.CryptoSigner, expiresAfter *uint64, optionalArgs ...interface{}) (map[string]interface{}, error) {
	if cryptoSigner == nil {
		return nil, fmt.Errorf("cryptoSigner is nil")
	}
	if err := ensureStructAction(action); err != nil {
		return nil, err
	}
	hash, err := CreateL1ActionHash(action, nonce, "", expiresAfter)
	if err != nil {
		return nil, err
	}
	isTestnet := true
	if len(optionalArgs) > 0 {
		if v, ok := optionalArgs[0].(bool); ok {
			isTestnet = v
		}
	}
	phantomAgent := ConstructPhantomAgent(hash, isTestnet)

	var zeroAddress interface{} = ethaddr.ZEROAddress
	var chainId interface{} = 1337
	var domain interface{} = map[string]interface{}{
		"chainId":           chainId,
		"name":              "Exchange",
		"verifyingContract": zeroAddress,
		"version":           "1",
	}
	var messageTypes interface{} = map[string]interface{}{
		"Agent": []interface{}{map[string]interface{}{
			"name": "source",
			"type": "string",
		}, map[string]interface{}{
			"name": "connectionId",
			"type": "bytes32",
		}},
	}
	msg := EthEncodeStructuredData(domain, messageTypes, phantomAgent)
	signature := SignMessage(msg, cryptoSigner)
	sigMap, ok := signature.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected signature format %T", signature)
	}
	return sigMap, nil
}

func ActionHash(action interface{}, vaultAddress interface{}, nonce interface{}) interface{} {
	var dataBinary interface{} = utils.Packb(action)
	var dataHex interface{} = utils.BinaryToBase16(dataBinary)
	var data interface{} = dataHex
	data = utils.Add(data, utils.Add("00000", utils.IntToBase16(nonce)))
	if utils.IsTrue(utils.IsEqual(vaultAddress, nil)) {
		data = utils.Add(data, "00")
	} else {
		data = utils.Add(data, "01")
		data = utils.Add(data, vaultAddress)
	}
	return utils.ExchangeHash(utils.ExchangeBase16ToBinary(data), utils.Keccak, "binary")
}

func ConstructPhantomAgent(hash interface{}, optionalArgs ...interface{}) interface{} {

	isTestnet := utils.GetArg(optionalArgs, 0, true)
	_ = isTestnet
	var source interface{} = utils.Ternary(utils.IsTrue((isTestnet)), "b", "a")

	return map[string]interface{}{
		"source":       source,
		"connectionId": hash,
	}
}

// CreateL1ActionHash 使用 ugorji/go/codec 进行 msgpack 编码，生成 L1 action 的 keccak256 哈希
// action: 任意可被 msgpack 序列化的结构
// nonce: 唯一请求 ID，建议用毫秒时间戳
// vaultAddrHex: 可选的 Vault 地址，形如 "0x..."，不使用时传空串
// expiresAfter: 可选的过期时间，毫秒级时间戳，使用 nil 表示不设置
func CreateL1ActionHash(
	action interface{},
	nonce uint64,
	vaultAddrHex string,
	expiresAfter *uint64,
) (string, error) {
	// 1. Action 序列化为 msgpack
	var mh codec.MsgpackHandle
	buf := &bytes.Buffer{}
	enc := codec.NewEncoder(buf, &mh)
	if err := enc.Encode(action); err != nil {
		return "", err
	}
	actionBytes := buf.Bytes()

	// 2. Nonce 转为 8 字节大端
	nonceBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(nonceBytes, nonce)

	// 3. Vault address marker + bytes
	vaultMarker := []byte{0}
	var vaultBytes []byte
	if strings.HasPrefix(vaultAddrHex, "0x") {
		vaultMarker = []byte{1}
		b, err := hex.DecodeString(vaultAddrHex[2:])
		if err != nil {
			return "", err
		}
		vaultBytes = b
	}

	// Expires 部分：只看指针不看值
	var expiresMarker []byte
	var expiresBytes []byte
	if expiresAfter != nil {
		expiresMarker = []byte{0}
		expiresBytes = make([]byte, 8)
		binary.BigEndian.PutUint64(expiresBytes, *expiresAfter)
	}

	// 5. 拼接所有部分
	chunks := [][]byte{
		actionBytes,   // msgpack(action)
		nonceBytes,    // 8-byte nonce
		vaultMarker,   // vault 存在标记
		vaultBytes,    // vault 地址 bytes
		expiresMarker, // expires 存在标记
		expiresBytes,  // expires bytes
	}
	data := bytes.Join(chunks, nil)

	// 6. Keccak256 哈希，返回带 "0x" 前缀的十六进制字符串
	h := crypto.Keccak256(data)
	return "0x" + hex.EncodeToString(h), nil
}

func CryptoSignerFromPrivateKey(ecdsakey *ecdsa.PrivateKey) (signer.CryptoSigner, error) {

	return func(digest []byte) ([]byte, error) {
		return crypto.Sign(digest, ecdsakey)
	}, nil
}

func ensureStructAction(action interface{}) error {
	if action == nil {
		return fmt.Errorf("action is nil")
	}
	val := reflect.ValueOf(action)
	for val.Kind() == reflect.Pointer {
		if val.IsNil() {
			return fmt.Errorf("action pointer is nil")
		}
		val = val.Elem()
	}
	if val.Kind() == reflect.Map {
		return fmt.Errorf("SignL1Action requires struct action to preserve field order")
	}
	return nil
}
