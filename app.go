package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/server/api"
	"github.com/cosmos/cosmos-sdk/server/config"
	servertypes "github.com/cosmos/cosmos-sdk/server/types"
	"github.com/cosmos/cosmos-sdk/store/streaming"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/cosmos/cosmos-sdk/version"
	"github.com/cosmos/cosmos-sdk/x/auth"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	"github.com/cosmos/cosmos-sdk/x/auth/ante"
	authsims "github.com/cosmos/cosmos-sdk/x/auth/simulation"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/auth/vesting"
	vestingtypes "github.com/cosmos/cosmos-sdk/x/auth/vesting/types"
	"github.com/cosmos/cosmos-sdk/x/bank"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/cosmos/cosmos-sdk/x/capability"
	capabilitykeeper "github.com/cosmos/cosmos-sdk/x/capability/keeper"
	capabilitytypes "github.com/cosmos/cosmos-sdk/x/capability/types"
	"github.com/cosmos/cosmos-sdk/x/consensus"
	consensusparamkeeper "github.com/cosmos/cosmos-sdk/x/consensus/keeper"
	consensusparamtypes "github.com/cosmos/cosmos-sdk/x/consensus/types"
	"github.com/cosmos/cosmos-sdk/x/crisis"
	crisiskeeper "github.com/cosmos/cosmos-sdk/x/crisis/keeper"
	crisistypes "github.com/cosmos/cosmos-sdk/x/crisis/types"
	distr "github.com/cosmos/cosmos-sdk/x/distribution"
	distrkeeper "github.com/cosmos/cosmos-sdk/x/distribution/keeper"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	"github.com/cosmos/cosmos-sdk/x/evidence"
	evidencekeeper "github.com/cosmos/cosmos-sdk/x/evidence/keeper"
	evidencetypes "github.com/cosmos/cosmos-sdk/x/evidence/types"
	"github.com/cosmos/cosmos-sdk/x/feegrant"
	feegrantkeeper "github.com/cosmos/cosmos-sdk/x/feegrant/keeper"
	feegrantmodule "github.com/cosmos/cosmos-sdk/x/feegrant/module"
	"github.com/cosmos/cosmos-sdk/x/genutil"
	genutiltypes "github.com/cosmos/cosmos-sdk/x/genutil/types"
	"github.com/cosmos/cosmos-sdk/x/gov"
	govclient "github.com/cosmos/cosmos-sdk/x/gov/client"
	govkeeper "github.com/cosmos/cosmos-sdk/x/gov/keeper"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
	"github.com/cosmos/cosmos-sdk/x/group"
	groupkeeper "github.com/cosmos/cosmos-sdk/x/group/keeper"
	grouptypes "github.com/cosmos/cosmos-sdk/x/group/types"
	"github.com/cosmos/cosmos-sdk/x/mint"
	mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	"github.com/cosmos/cosmos-sdk/x/params"
	paramsclient "github.com/cosmos/cosmos-sdk/x/params/client"
	paramskeeper "github.com/cosmos/cosmos-sdk/x/params/keeper"
	paramstypes "github.com/cosmos/cosmos-sdk/x/params/types"
	paramproposal "github.com/cosmos/cosmos-sdk/x/params/types/proposal"
	"github.com/cosmos/cosmos-sdk/x/slashing"
	slashingkeeper "github.com/cosmos/cosmos-sdk/x/slashing/keeper"
	slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
	"github.com/cosmos/cosmos-sdk/x/staking"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/cosmos/cosmos-sdk/x/upgrade"
	upgradeclient "github.com/cosmos/cosmos-sdk/x/upgrade/client"
	upgradekeeper "github.com/cosmos/cosmos-sdk/x/upgrade/keeper"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"

	"github.com/cosmos/ibc-go/v7/modules/apps/transfer"
	ibctransferkeeper "github.com/cosmos/ibc-go/v7/modules/apps/transfer/keeper"
	ibctransfertypes "github.com/cosmos/ibc-go/v7/modules/apps/transfer/types"
	ibc "github.com/cosmos/ibc-go/v7/modules/core"
	ibcclient "github.com/cosmos/ibc-go/v7/modules/core/02-client"
	ibcclienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	ibcporttypes "github.com/cosmos/ibc-go/v7/modules/core/05-port/types"
	ibchost "github.com/cosmos/ibc-go/v7/modules/core/24-host"
	ibckeeper "github.com/cosmos/ibc-go/v7/modules/core/keeper"

	"github.com/CosmWasm/wasmd/x/wasm"
	wasmkeeper "github.com/CosmWasm/wasmd/x/wasm/keeper"
	wasmtypes "github.com/CosmWasm/wasmd/x/wasm/types"

	"github.com/fisherprotocol/fisher-chain/x/fisher"
	fisherkeeper "github.com/fisherprotocol/fisher-chain/x/fisher/keeper"
	fishertypes "github.com/fisherprotocol/fisher-chain/x/fisher/types"
	"github.com/fisherprotocol/fisher-chain/x/exchange"
	exchangekeeper "github.com/fisherprotocol/fisher-chain/x/exchange/keeper"
	exchangetypes "github.com/fisherprotocol/fisher-chain/x/exchange/types"
	"github.com/fisherprotocol/fisher-chain/x/bridge"
	bridgekeeper "github.com/fisherprotocol/fisher-chain/x/bridge/keeper"
	bridgeTypes "github.com/fisherprotocol/fisher-chain/x/bridge/types"

	"github.com/spf13/cast"
)

const (
	AccountAddressPrefix = "fisher"
	Name                 = "fisher"
)

var (
	DefaultNodeHome = os.ExpandEnv("$HOME/.fisherd")

	ModuleBasics = module.NewBasicManager(
		auth.AppModuleBasic{},
		genutil.NewAppModuleBasic(genutiltypes.DefaultMessageValidator),
		bank.AppModuleBasic{},
		capability.AppModuleBasic{},
		staking.AppModuleBasic{},
		mint.AppModuleBasic{},
		distr.AppModuleBasic{},
		gov.NewAppModuleBasic(
			[]govclient.ProposalHandler{
				paramsclient.ProposalHandler,
				upgradeclient.LegacyProposalHandler,
				upgradeclient.LegacyCancelProposalHandler,
			},
		),
		params.AppModuleBasic{},
		crisis.AppModuleBasic{},
		slashing.AppModuleBasic{},
		feegrantmodule.AppModuleBasic{},
		upgrade.AppModuleBasic{},
		evidence.AppModuleBasic{},
		vesting.AppModuleBasic{},
		group.AppModuleBasic{},
		consensus.AppModuleBasic{},
		ibc.AppModuleBasic{},
		transfer.AppModuleBasic{},
		wasm.AppModuleBasic{},
		fisher.AppModuleBasic{},
		exchange.AppModuleBasic{},
		bridge.AppModuleBasic{},
	)

	maccPerms = map[string][]string{
		authtypes.FeeCollectorName:     nil,
		distrtypes.ModuleName:          nil,
		minttypes.ModuleName:           {authtypes.Minter},
		stakingtypes.BondedPoolName:    {authtypes.Burner, authtypes.Staking},
		stakingtypes.NotBondedPoolName: {authtypes.Burner, authtypes.Staking},
		govtypes.ModuleName:            {authtypes.Burner},
		ibctransfertypes.ModuleName:    {authtypes.Minter, authtypes.Burner},
		wasmtypes.ModuleName:           {authtypes.Burner},
		fishertypes.ModuleName:         {authtypes.Minter, authtypes.Burner},
		exchangetypes.ModuleName:       nil,
		bridgeTypes.ModuleName:         nil,
	}
)

var (
	_ servertypes.Application = (*FisherApp)(nil)
)

type FisherApp struct {
	*baseapp.BaseApp

	cdc               *codec.LegacyAmino
	appCodec          codec.Codec
	interfaceRegistry types.InterfaceRegistry

	invCheckPeriod uint

	keys    map[string]*storetypes.KVStoreKey
	tkeys   map[string]*storetypes.TransientStoreKey
	memKeys map[string]*storetypes.MemoryStoreKey

	keepers struct {
		AccountKeeper         authkeeper.AccountKeeper
		BankKeeper            bankkeeper.Keeper
		CapabilityKeeper      *capabilitykeeper.Keeper
		StakingKeeper         *stakingkeeper.Keeper
		SlashingKeeper        slashingkeeper.Keeper
		MintKeeper            mintkeeper.Keeper
		DistrKeeper           distrkeeper.Keeper
		GovKeeper             govkeeper.Keeper
		CrisisKeeper          *crisiskeeper.Keeper
		UpgradeKeeper         *upgradekeeper.Keeper
		ParamsKeeper          paramskeeper.Keeper
		EvidenceKeeper        evidencekeeper.Keeper
		FeeGrantKeeper        feegrantkeeper.Keeper
		GroupKeeper           groupkeeper.Keeper
		ConsensusParamsKeeper consensusparamkeeper.Keeper

		IBCKeeper        *ibckeeper.Keeper
		TransferKeeper   ibctransferkeeper.Keeper
		WasmKeeper       wasmkeeper.Keeper
		FisherKeeper     fisherkeeper.Keeper
		ExchangeKeeper   exchangekeeper.Keeper
		BridgeKeeper     bridgekeeper.Keeper
	}

	mm *module.Manager
	sm *module.SimulationManager
}

func NewFisherApp(
	logger log.Logger,
	db dbm.DB,
	traceStore io.Writer,
	loadLatest bool,
	appOpts servertypes.AppOptions,
	baseAppOptions ...func(*baseapp.BaseApp),
) *FisherApp {
	interfaceRegistry, _ := types.NewInterfaceRegistryWithOptions(types.InterfaceRegistryOptions{
		ProtoFiles: proto.HybridResolver,
	})
	appCodec := codec.NewProtoCodec(interfaceRegistry)
	legacyAmino := codec.NewLegacyAmino()
	cdc := legacyAmino

	keys := sdk.NewKVStoreKeys(
		authtypes.StoreKey, banktypes.StoreKey, stakingtypes.StoreKey,
		minttypes.StoreKey, distrtypes.StoreKey, slashingtypes.StoreKey,
		govtypes.StoreKey, paramstypes.StoreKey, ibchost.StoreKey, upgradetypes.StoreKey,
		evidencetypes.StoreKey, ibctransfertypes.StoreKey, capabilitytypes.StoreKey,
		feegrant.StoreKey, wasmtypes.StoreKey, group.StoreKey, consensusparamtypes.StoreKey,
		fishertypes.StoreKey, exchangetypes.StoreKey, bridgeTypes.StoreKey,
	)
	tkeys := sdk.NewTransientStoreKeys(paramstypes.TStoreKey)
	memKeys := sdk.NewMemoryStoreKeys(capabilitytypes.MemStoreKey)

	app := &FisherApp{
		BaseApp:           baseapp.NewBaseApp(Name, logger, db, cdc, baseAppOptions...),
		cdc:               cdc,
		appCodec:          appCodec,
		interfaceRegistry: interfaceRegistry,
		invCheckPeriod:    cast.ToUint(appOpts.Get(server.FlagInvCheckPeriod)),
		keys:              keys,
		tkeys:             tkeys,
		memKeys:           memKeys,
	}

	app.keepers.ParamsKeeper = initParamsKeeper(appCodec, legacyAmino, keys[paramstypes.StoreKey], tkeys[paramstypes.TStoreKey])

	app.keepers.CapabilityKeeper = capabilitykeeper.NewKeeper(appCodec, keys[capabilitytypes.StoreKey], memKeys[capabilitytypes.MemStoreKey])

	app.keepers.ConsensusParamsKeeper = consensusparamkeeper.NewKeeper(appCodec, keys[consensusparamtypes.StoreKey], authtypes.NewModuleAddress(govtypes.ModuleName).String())
	app.SetParamStore(&app.keepers.ConsensusParamsKeeper)

	app.keepers.AccountKeeper = authkeeper.NewAccountKeeper(
		appCodec,
		keys[authtypes.StoreKey],
		authtypes.ProtoBaseAccount,
		maccPerms,
		AccountAddressPrefix,
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.BankKeeper = bankkeeper.NewBaseKeeper(
		appCodec,
		keys[banktypes.StoreKey],
		app.keepers.AccountKeeper,
		app.BlockedModuleAccountAddrs(),
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.StakingKeeper = stakingkeeper.NewKeeper(
		appCodec,
		keys[stakingtypes.StoreKey],
		app.keepers.AccountKeeper,
		app.keepers.BankKeeper,
		authtypes.NewModuleAddress(govtypes.MododuleName).String(),
	)

	app.keepers.MintKeeper = mintkeeper.NewKeeper(
		appCodec,
		keys[minttypes.StoreKey],
		app.keepers.StakingKeeper,
		app.keepers.AccountKeeper,
		app.keepers.BankKeeper,
		authtypes.FeeCollectorName,
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.DistrKeeper = distrkeeper.NewKeeper(
		appCodec,
		keys[distrtypes.StoreKey],
		app.keepers.AccountKeeper,
		app.keepers.BankKeeper,
		app.keepers.StakingKeeper,
		authtypes.FeeCollectorName,
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.SlashingKeeper = slashingkeeper.NewKeeper(
		appCodec,
		keys[slashingtypes.StoreKey],
		app.keepers.StakingKeeper,
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.CrisisKeeper = crisiskeeper.NewKeeper(
		appCodec,
		keys[crisistypes.StoreKey],
		app.keepers.BankKeeper,
		authtypes.FeeCollectorName,
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.FeeGrantKeeper = feegrantkeeper.NewKeeper(
		appCodec,
		keys[feegrant.StoreKey],
		app.keepers.AccountKeeper,
	)

	app.keepers.GroupKeeper = groupkeeper.NewKeeper(
		keys[group.StoreKey],
		appCodec,
		app.keepers.AccountKeeper,
		app.keepers.BankKeeper,
		app.keepers.StakingKeeper,
		app.MsgServiceRouter(),
	)

	app.keepers.UpgradeKeeper = upgradekeeper.NewKeeper(
		skipUpgradeHeights,
		keys[upgradetypes.StoreKey],
		appCodec,
		homePath,
		app.BaseApp,
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.IBCKeeper = ibckeeper.NewKeeper(
		appCodec,
		keys[ibchost.StoreKey],
		app.keepers.StakingKeeper,
		app.keepers.UpgradeKeeper,
		scopedIBCKeeper,
	)

	app.keepers.TransferKeeper = ibctransferkeeper.NewKeeper(
		appCodec,
		keys[ibctransfertypes.StoreKey],
		app.keepers.IBCKeeper.ChannelKeeper,
		app.keepers.IBCKeeper.ChannelKeeper,
		&app.keepers.IBCKeeper.PortKeeper,
		app.keepers.AccountKeeper,
		app.keepers.BankKeeper,
		scopedTransferKeeper,
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.WasmKeeper = wasmkeeper.NewKeeper(
		appCodec,
		keys[wasmtypes.StoreKey],
		app.keepers.AccountKeeper,
		app.keepers.BankKeeper,
		app.keepers.StakingKeeper,
		distrkeeper.NewQuerier(app.keepers.DistrKeeper),
		app.keepers.IBCKeeper.ChannelKeeper,
		&app.keepers.IBCKeeper.PortKeeper,
		scopedWasmKeeper,
		app.keepers.TransferKeeper,
		app.MsgServiceRouter(),
		app.GRPCQueryRouter(),
		wasmtypes.DefaultWasmConfig(),
		wasmkeeper.BuiltInCapabilities(),
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.FisherKeeper = fisherkeeper.NewKeeper(
		appCodec,
		keys[fishertypes.StoreKey],
		app.keepers.BankKeeper,
		app.keepers.AccountKeeper,
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.ExchangeKeeper = exchangekeeper.NewKeeper(
		appCodec,
		keys[exchangetypes.StoreKey],
		app.keepers.BankKeeper,
		app.keepers.AccountKeeper,
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.BridgeKeeper = bridgekeeper.NewKeeper(
		appCodec,
		keys[bridgeTypes.StoreKey],
		app.keepers.BankKeeper,
		app.keepers.AccountKeeper,
		app.keepers.IBCKeeper,
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.GovKeeper = govkeeper.NewKeeper(
		appCodec,
		keys[govtypes.StoreKey],
		app.keepers.AccountKeeper,
		app.keepers.BankKeeper,
		app.keepers.StakingKeeper,
		app.keepers.DistrKeeper,
		app.MsgServiceRouter(),
		govtypes.DefaultConfig(),
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	app.keepers.EvidenceKeeper = *evidencekeeper.NewKeeper(
		appCodec,
		keys[evidencetypes.StoreKey],
		app.keepers.StakingKeeper,
		app.keepers.SlashingKeeper,
	)

	app.keepers.CapabilityKeeper.Seal()

	app.mm = module.NewManager(
		genutil.NewAppModule(app.keepers.AccountKeeper, app.keepers.StakingKeeper, app.BaseApp.DeliverTx, encodingConfig.TxConfig),
		auth.NewAppModule(appCodec, app.keepers.AccountKeeper, authsims.RandomGenesisAccounts, app.keepers.BankKeeper),
		vesting.NewAppModule(app.keepers.AccountKeeper, app.keepers.BankKeeper),
		bank.NewAppModule(appCodec, app.keepers.BankKeeper, app.keepers.AccountKeeper),
		capability.NewAppModule(appCodec, *app.keepers.CapabilityKeeper, false),
		crisis.NewAppModule(app.keepers.CrisisKeeper, app.keepers.BankKeeper, app.keepers.StakingKeeper, app.keepers.DistrKeeper, app.keepers.AccountKeeper),
		feegrantmodule.NewAppModule(appCodec, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.keepers.FeeGrantKeeper, app.interfaceRegistry),
		gov.NewAppModule(appCodec, &app.keepers.GovKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.keepers.StakingKeeper),
		mint.NewAppModule(appCodec, app.keepers.MintKeeper, app.keepers.AccountKeeper, nil),
		slashing.NewAppModule(appCodec, app.keepers.SlashingKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.keepers.StakingKeeper),
		distr.NewAppModule(appCodec, app.keepers.DistrKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.keepers.StakingKeeper),
		staking.NewAppModule(appCodec, app.keepers.StakingKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.keepers.DistrKeeper),
		upgrade.NewAppModule(app.keepers.UpgradeKeeper),
		evidence.NewAppModule(app.keepers.EvidenceKeeper),
		params.NewAppModule(app.keepers.ParamsKeeper),
		group.NewAppModule(appCodec, app.keepers.GroupKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.keepers.StakingKeeper),
		consensus.NewAppModule(appCodec, app.keepers.ConsensusParamsKeeper),
		ibc.NewAppModule(app.keepers.IBCKeeper),
		transfer.NewAppModule(app.keepers.TransferKeeper),
		wasm.NewAppModule(appCodec, &app.keepers.WasmKeeper, app.keepers.StakingKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.MsgServiceRouter()),
		fisher.NewAppModule(appCodec, app.keepers.FisherKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper),
		exchange.NewAppModule(appCodec, app.keepers.ExchangeKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper),
		bridge.NewAppModule(appCodec, app.keepers.BridgeKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper),
	)

	app.mm.SetOrderEndBlockers(
		crisistypes.ModuleName,
		govtypes.ModuleName,
		stakingtypes.ModuleName,
		ibctransfertypes.ModuleName,
		ibchost.ModuleName,
		wasmtypes.ModuleName,
		fishertypes.ModuleName,
		exchangetypes.ModuleName,
		bridgeTypes.ModuleName,
	)

	app.mm.SetOrderInitGenesis(
		capabilitytypes.ModuleName,
		authtypes.ModuleName,
		banktypes.ModuleName,
		distrtypes.ModuleName,
		stakingtypes.ModuleName,
		slashingtypes.ModuleName,
		govtypes.ModuleName,
		minttypes.ModuleName,
		crisistypes.ModuleName,
		ibctransfertypes.ModuleName,
		ibchost.ModuleName,
		evidencetypes.ModuleName,
		feegrant.ModuleName,
		paramstypes.ModuleName,
		upgradetypes.ModuleName,
		vestingtypes.ModuleName,
		group.ModuleName,
		consensusparamtypes.ModuleName,
		wasmtypes.ModuleName,
		fishertypes.ModuleName,
		exchangetypes.ModuleName,
		bridgeTypes.ModuleName,
		genutiltypes.ModuleName,
	)

	app.mm.RegisterInvariants(app.keepers.CrisisKeeper)
	app.mm.RegisterRoutes(app.Router(), app.QueryRouter(), encodingConfig.Amino)

	app.sm = module.NewSimulationManager(
		auth.NewAppModule(appCodec, app.keepers.AccountKeeper, authsims.RandomGenesisAccounts, app.keepers.BankKeeper),
		bank.NewAppModule(appCodec, app.keepers.BankKeeper, app.keepers.AccountKeeper),
		capability.NewAppModule(appCodec, *app.keepers.CapabilityKeeper, false),
		feegrantmodule.NewAppModule(appCodec, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.keepers.FeeGrantKeeper, app.interfaceRegistry),
		gov.NewAppModule(appCodec, &app.keepers.GovKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.keepers.StakingKeeper),
		mint.NewAppModule(appCodec, app.keepers.MintKeeper, app.keepers.AccountKeeper, nil),
		staking.NewAppModule(appCodec, app.keepers.StakingKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.keepers.DistrKeeper),
		distr.NewAppModule(appCodec, app.keepers.DistrKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.keepers.StakingKeeper),
		slashing.NewAppModule(appCodec, app.keepers.SlashingKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.keepers.StakingKeeper),
		params.NewAppModule(app.keepers.ParamsKeeper),
		evidence.NewAppModule(app.keepers.EvidenceKeeper),
		group.NewAppModule(appCodec, app.keepers.GroupKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.keepers.StakingKeeper),
		wasm.NewAppModule(appCodec, &app.keepers.WasmKeeper, app.keepers.StakingKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper, app.MsgServiceRouter()),
		fisher.NewAppModule(appCodec, app.keepers.FisherKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper),
		exchange.NewAppModule(appCodec, app.keepers.ExchangeKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper),
		bridge.NewAppModule(appCodec, app.keepers.BridgeKeeper, app.keepers.AccountKeeper, app.keepers.BankKeeper),
	)

	app.sm.RegisterStoreDecoders()

	app.MountKVStores(keys)
	app.MountTransientStores(tkeys)
	app.MountMemoryStores(memKeys)

	app.SetInitChainer(app.InitChainer)
	app.SetBeginBlocker(app.BeginBlocker)
	app.SetEndBlocker(app.EndBlocker)

	anteHandler, err := NewAnteHandler(
		HandlerOptions{
			HandlerOptions: ante.HandlerOptions{
				AccountKeeper:   app.keepers.AccountKeeper,
				BankKeeper:      app.keepers.BankKeeper,
				FeegrantKeeper:  app.keepers.FeeGrantKeeper,
				SignModeHandler: encodingConfig.TxConfig.SignModeHandler(),
				SigGasConsumer:  ante.DefaultSigVerificationGasConsumer,
			},
			IBCKeeper:         app.keepers.IBCKeeper,
			WasmConfig:        &wasmtypes.DefaultWasmConfig(),
			TxCounterStoreKey: keys[wasmtypes.StoreKey],
		},
	)
	if err != nil {
		panic(fmt.Errorf("failed to create ante handler: %s", err))
	}

	app.SetAnteHandler(anteHandler)
	app.SetInitChainer(app.InitChainer)
	app.SetBeginBlocker(app.BeginBlocker)
	app.SetEndBlocker(app.EndBlocker)

	if loadLatest {
		if err := app.LoadLatestVersion(); err != nil {
			panic(fmt.Errorf("error loading last version: %s", err))
		}
	}

	return app
}

func (app *FisherApp) InitChainer(ctx sdk.Context, req *abci.RequestInitChain) (*abci.ResponseInitChain, error) {
	var genesisState GenesisState
	if err := json.Unmarshal(req.AppStateBytes, &genesisState); err != nil {
		panic(err)
	}

	app.keepers.UpgradeKeeper.SetModuleVersionMap(ctx, app.mm.GetVersionMap())

	return app.mm.InitGenesis(ctx, app.appCodec, genesisState)
}

func (app *FisherApp) BeginBlocker(ctx sdk.Context, req *abci.RequestBeginBlock) (*abci.ResponseBeginBlock, error) {
	return app.mm.BeginBlock(ctx, req)
}

func (app *FisherApp) EndBlocker(ctx sdk.Context, req *abci.RequestEndBlock) (*abci.ResponseEndBlock, error) {
	return app.mm.EndBlock(ctx, req)
}

func (app *FisherApp) LoadLatestVersion() error {
	return app.BaseApp.LoadLatestVersion()
}

func (app *FisherApp) ModuleAccountAddrs() map[string]bool {
	modAccAddrs := make(map[string]bool)
	for acc := range maccPerms {
		modAccAddrs[authtypes.NewModuleAddress(acc).String()] = true
	}

	return modAccAddrs
}

func (app *FisherApp) BlockedModuleAccountAddrs() map[string]bool {
	modAccAddrs := app.ModuleAccountAddrs()
	delete(modAccAddrs, authtypes.NewModuleAddress(govtypes.ModuleName).String())

	return modAccAddrs
}

func initParamsKeeper(appCodec codec.BinaryCodec, legacyAmino *codec.LegacyAmino, key, tkey storetypes.StoreKey) paramskeeper.Keeper {
	paramsKeeper := paramskeeper.NewKeeper(appCodec, legacyAmino, key, tkey)

	paramsKeeper.Subspace(authtypes.ModuleName)
	paramsKeeper.Subspace(banktypes.ModuleName)
	paramsKeeper.Subspace(stakingtypes.ModuleName)
	paramsKeeper.Subspace(minttypes.ModuleName)
	paramsKeeper.Subspace(distrtypes.ModuleName)
	paramsKeeper.Subspace(slashingtypes.ModuleName)
	paramsKeeper.Subspace(govtypes.ModuleName).WithKeyTable(govv1.ParamKeyTable())
	paramsKeeper.Subspace(crisistypes.ModuleName)
	paramsKeeper.Subspace(ibctransfertypes.ModuleName)
	paramsKeeper.Subspace(ibchost.ModuleName)
	paramsKeeper.Subspace(wasmtypes.ModuleName)
	paramsKeeper.Subspace(fishertypes.ModuleName)
	paramsKeeper.Subspace(exchangetypes.ModuleName)
	paramsKeeper.Subspace(bridgeTypes.ModuleName)

	return paramsKeeper
}
