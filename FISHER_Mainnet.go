package main

import (
    "fmt"
    "time"
)

// ===================== Конфигурация FISHER =====================
var FisherConfig = struct{
    Name string
    Symbol string
    PriceUSD int64
    DailyRewardPercent float64
    CommissionPercent int64
    LogoURL string
}{
    Name: "FISHER",
    Symbol: "FISHER",
    PriceUSD: 666,
    DailyRewardPercent: 0.13,
    CommissionPercent: 10,
    LogoURL: "https://i.postimg.cc/mZ3pdWyJ/image-3.png",
}

// Главный кошелек для доходов
var MainWallet = "0x1F51415288f00e50161882A7702D8511208B3Dd8"

// ===================== Структуры =====================
type Wallet struct {
    Address string
    Balances map[string]int64
}

type Currency struct {
    Holders map[string]int64
    TotalSupply int64
}

type Network struct {
    Name string
    Wallet Wallet
    Currency Currency
}

var Networks []Network

// ===================== Инициализация =====================
func InitNetworks() {
    networkNames := []string{"Ethereum","BSC","Polygon","Avalanche","Fantom","Arbitrum","Optimism","Solana","Cosmos"}
    for _, n := range networkNames {
        w := Wallet{Address: GenerateNativeWallet(n), Balances: make(map[string]int64)}
        c := Currency{Holders: make(map[string]int64), TotalSupply:0}
        Networks = append(Networks, Network{Name:n, Wallet:w, Currency:c})
    }
}

// ===================== Минтинг FISHER =====================
func MintFisher(user string, usdAmount int64, networkName string) {
    for i, net := range Networks {
        if net.Name == networkName {
            amountFisher := usdAmount / FisherConfig.PriceUSD
            fee := amountFisher * FisherConfig.CommissionPercent / 100
            mintAmount := amountFisher - fee

            net.Currency.Holders[user] += mintAmount
            net.Currency.Holders[MainWallet] += fee
            net.Currency.TotalSupply += amountFisher
            Networks[i] = net
            fmt.Printf("[%s] Minted %d FISHER to %s (+%d fee)\n", networkName, mintAmount, user, fee)
            return
        }
    }
}

// ===================== Автопродажа FISHER =====================
func AutoSellFisher(user string, usdAmount int64, networkName string) {
    MintFisher(user, usdAmount, networkName)
}

// ===================== Swap =====================
func SwapFisher(user, fromToken, toToken, networkName string, amount int64) int64 {
    for i, net := range Networks {
        if net.Name == networkName {
            fee := amount * FisherConfig.CommissionPercent / 100
            amountAfterFee := amount - fee

            net.Currency.Holders[user] -= amount
            net.Currency.Holders[user] += amountAfterFee
            net.Currency.Holders[MainWallet] += fee
            Networks[i] = net
            fmt.Printf("[%s] Swapped %d FISHER for %s (+%d fee)\n", networkName, amountAfterFee, toToken, fee)
            return amountAfterFee
        }
    }
    return 0
}

// ===================== Bridge =====================
func BridgeFisher(user, fromNet, toNet string, amount int64) {
    var fromNetwork, toNetwork *Network
    for i := range Networks {
        if Networks[i].Name == fromNet {
            fromNetwork = &Networks[i]
        }
        if Networks[i].Name == toNet {
            toNetwork = &Networks[i]
        }
    }
    if fromNetwork == nil || toNetwork == nil {
        fmt.Println("Network not found!")
        return
    }

    fee := amount * FisherConfig.CommissionPercent / 100
    amountAfterFee := amount - fee

    fromNetwork.Currency.Holders[user] -= amount
    toNetwork.Currency.Holders[user] += amountAfterFee
    toNetwork.Currency.Holders[MainWallet] += fee
    fmt.Printf("Bridged %d FISHER from %s to %s (+%d fee)\n", amountAfterFee, fromNet, toNet, fee)
}

// ===================== Доход от акций =====================
func DailyReward() {
    for i, net := range Networks {
        for addr, balance := range net.Currency.Holders {
            if addr != MainWallet {
                reward := int64(float64(balance) * FisherConfig.DailyRewardPercent/100)
                net.Currency.Holders[addr] += reward
                net.Currency.TotalSupply += reward
            }
        }
        Networks[i] = net
    }
}

// ===================== Генерация нативного кошелька =====================
func GenerateNativeWallet(network string) string {
    return fmt.Sprintf("FISHER_%s_%d", network, time.Now().UnixNano())
}

// ===================== Главная функция для теста =====================
func main() {
    InitNetworks()
    user := "User1"

    AutoSellFisher(user, 666, "Ethereum")
    MintFisher(user, 1332, "BSC")
    SwapFisher(user, "FISHER", "USD", "Ethereum", 1)
    BridgeFisher(user, "Ethereum", "Polygon", 1)
    DailyReward()

    fmt.Println("=== Балансы ===")
    for _, net := range Networks {
        fmt.Printf("[%s] Holders: %+v, TotalSupply: %d\n", net.Name, net.Currency.Holders, net.Currency.TotalSupply)
    }
}
