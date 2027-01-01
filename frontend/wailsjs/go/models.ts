export namespace backend {
	
	export class CorrelationAlgoScore {
	    Algorithm: string;
	    Score: number;
	    PValue: number;
	    Lag: number;
	    LagSec: number;
	    SampleCount: number;
	    Var1: string;
	    Var2: string;
	
	    static createFrom(source: any = {}) {
	        return new CorrelationAlgoScore(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Algorithm = source["Algorithm"];
	        this.Score = source["Score"];
	        this.PValue = source["PValue"];
	        this.Lag = source["Lag"];
	        this.LagSec = source["LagSec"];
	        this.SampleCount = source["SampleCount"];
	        this.Var1 = source["Var1"];
	        this.Var2 = source["Var2"];
	    }
	}
	export class CorrelationCandidate {
	    PollingID: string;
	    NodeID: string;
	    NodeName: string;
	    PollingName: string;
	    Type: string;
	    Mode: string;
	    PollInt: number;
	    LogMode: number;
	    VectorCols: string;
	    Keys: string[];
	
	    static createFrom(source: any = {}) {
	        return new CorrelationCandidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.PollingID = source["PollingID"];
	        this.NodeID = source["NodeID"];
	        this.NodeName = source["NodeName"];
	        this.PollingName = source["PollingName"];
	        this.Type = source["Type"];
	        this.Mode = source["Mode"];
	        this.PollInt = source["PollInt"];
	        this.LogMode = source["LogMode"];
	        this.VectorCols = source["VectorCols"];
	        this.Keys = source["Keys"];
	    }
	}
	export class CorrelationDiscoverItem {
	    PollingID1: string;
	    NodeID1: string;
	    NodeName1: string;
	    PollingName1: string;
	    Var1: string;
	    PollingID2: string;
	    NodeID2: string;
	    NodeName2: string;
	    PollingName2: string;
	    Var2: string;
	    Algorithm: string;
	    Score: number;
	    AbsScore: number;
	    PValue: number;
	    Lag: number;
	    LagSec: number;
	    SampleCount: number;
	    CrossNode: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CorrelationDiscoverItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.PollingID1 = source["PollingID1"];
	        this.NodeID1 = source["NodeID1"];
	        this.NodeName1 = source["NodeName1"];
	        this.PollingName1 = source["PollingName1"];
	        this.Var1 = source["Var1"];
	        this.PollingID2 = source["PollingID2"];
	        this.NodeID2 = source["NodeID2"];
	        this.NodeName2 = source["NodeName2"];
	        this.PollingName2 = source["PollingName2"];
	        this.Var2 = source["Var2"];
	        this.Algorithm = source["Algorithm"];
	        this.Score = source["Score"];
	        this.AbsScore = source["AbsScore"];
	        this.PValue = source["PValue"];
	        this.Lag = source["Lag"];
	        this.LagSec = source["LagSec"];
	        this.SampleCount = source["SampleCount"];
	        this.CrossNode = source["CrossNode"];
	    }
	}
	export class CorrelationDiscoverReq {
	    BasePollingID: string;
	    NodeIDs: string[];
	    Algorithm: string;
	    BucketSec: number;
	    StartTime: number;
	    EndTime: number;
	    MinAbsScore: number;
	    MinSamples: number;
	    CrossNodeOnly: boolean;
	    IncludeState: boolean;
	    MaxLag: number;
	    Limit: number;
	
	    static createFrom(source: any = {}) {
	        return new CorrelationDiscoverReq(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.BasePollingID = source["BasePollingID"];
	        this.NodeIDs = source["NodeIDs"];
	        this.Algorithm = source["Algorithm"];
	        this.BucketSec = source["BucketSec"];
	        this.StartTime = source["StartTime"];
	        this.EndTime = source["EndTime"];
	        this.MinAbsScore = source["MinAbsScore"];
	        this.MinSamples = source["MinSamples"];
	        this.CrossNodeOnly = source["CrossNodeOnly"];
	        this.IncludeState = source["IncludeState"];
	        this.MaxLag = source["MaxLag"];
	        this.Limit = source["Limit"];
	    }
	}
	export class CorrelationDiscoverRes {
	    Items: CorrelationDiscoverItem[];
	    TotalPollings: number;
	    EvaluatedPairs: number;
	    DurationMs: number;
	    BucketSec: number;
	    Error: string;
	
	    static createFrom(source: any = {}) {
	        return new CorrelationDiscoverRes(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Items = this.convertValues(source["Items"], CorrelationDiscoverItem);
	        this.TotalPollings = source["TotalPollings"];
	        this.EvaluatedPairs = source["EvaluatedPairs"];
	        this.DurationMs = source["DurationMs"];
	        this.BucketSec = source["BucketSec"];
	        this.Error = source["Error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CorrelationFeatureImportance {
	    Feature: string;
	    Var: string;
	    Lag: number;
	    Importance: number;
	
	    static createFrom(source: any = {}) {
	        return new CorrelationFeatureImportance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Feature = source["Feature"];
	        this.Var = source["Var"];
	        this.Lag = source["Lag"];
	        this.Importance = source["Importance"];
	    }
	}
	export class CorrelationLagPoint {
	    Lag: number;
	    LagSec: number;
	    Score: number;
	
	    static createFrom(source: any = {}) {
	        return new CorrelationLagPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Lag = source["Lag"];
	        this.LagSec = source["LagSec"];
	        this.Score = source["Score"];
	    }
	}
	export class CorrelationMatrixCell {
	    Var1: string;
	    Var2: string;
	    Score: number;
	    PValue: number;
	
	    static createFrom(source: any = {}) {
	        return new CorrelationMatrixCell(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Var1 = source["Var1"];
	        this.Var2 = source["Var2"];
	        this.Score = source["Score"];
	        this.PValue = source["PValue"];
	    }
	}
	export class CorrelationPairReq {
	    PollingID1: string;
	    PollingID2: string;
	    Vars1: string[];
	    Vars2: string[];
	    IncludeState: boolean;
	    Algorithm: string;
	    BucketSec: number;
	    StartTime: number;
	    EndTime: number;
	    MaxLag: number;
	
	    static createFrom(source: any = {}) {
	        return new CorrelationPairReq(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.PollingID1 = source["PollingID1"];
	        this.PollingID2 = source["PollingID2"];
	        this.Vars1 = source["Vars1"];
	        this.Vars2 = source["Vars2"];
	        this.IncludeState = source["IncludeState"];
	        this.Algorithm = source["Algorithm"];
	        this.BucketSec = source["BucketSec"];
	        this.StartTime = source["StartTime"];
	        this.EndTime = source["EndTime"];
	        this.MaxLag = source["MaxLag"];
	    }
	}
	export class CorrelationRegimeResult {
	    Accuracy: number;
	    BalancedAccuracy: number;
	    Labels: string[];
	    Confusion: number[][];
	    TargetVar: string;
	
	    static createFrom(source: any = {}) {
	        return new CorrelationRegimeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Accuracy = source["Accuracy"];
	        this.BalancedAccuracy = source["BalancedAccuracy"];
	        this.Labels = source["Labels"];
	        this.Confusion = source["Confusion"];
	        this.TargetVar = source["TargetVar"];
	    }
	}
	export class CorrelationPairRes {
	    PollingID1: string;
	    NodeID1: string;
	    NodeName1: string;
	    PollingName1: string;
	    SelectedVar1: string;
	    PollingID2: string;
	    NodeID2: string;
	    NodeName2: string;
	    PollingName2: string;
	    SelectedVar2: string;
	    Vars1: string[];
	    Vars2: string[];
	    BucketSec: number;
	    SampleCount: number;
	    Scores: CorrelationAlgoScore[];
	    PrimaryScore: number;
	    PrimaryPValue: number;
	    BestLag: number;
	    BestLagSec: number;
	    Slope: number;
	    Intercept: number;
	    Timestamps: number[];
	    Series1: number[];
	    Series2: number[];
	    NormSeries1: number[];
	    NormSeries2: number[];
	    LagProfile: CorrelationLagPoint[];
	    VarMatrix: CorrelationMatrixCell[];
	    FeatureImportances?: CorrelationFeatureImportance[];
	    RegimeResult?: CorrelationRegimeResult;
	    Error: string;
	
	    static createFrom(source: any = {}) {
	        return new CorrelationPairRes(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.PollingID1 = source["PollingID1"];
	        this.NodeID1 = source["NodeID1"];
	        this.NodeName1 = source["NodeName1"];
	        this.PollingName1 = source["PollingName1"];
	        this.SelectedVar1 = source["SelectedVar1"];
	        this.PollingID2 = source["PollingID2"];
	        this.NodeID2 = source["NodeID2"];
	        this.NodeName2 = source["NodeName2"];
	        this.PollingName2 = source["PollingName2"];
	        this.SelectedVar2 = source["SelectedVar2"];
	        this.Vars1 = source["Vars1"];
	        this.Vars2 = source["Vars2"];
	        this.BucketSec = source["BucketSec"];
	        this.SampleCount = source["SampleCount"];
	        this.Scores = this.convertValues(source["Scores"], CorrelationAlgoScore);
	        this.PrimaryScore = source["PrimaryScore"];
	        this.PrimaryPValue = source["PrimaryPValue"];
	        this.BestLag = source["BestLag"];
	        this.BestLagSec = source["BestLagSec"];
	        this.Slope = source["Slope"];
	        this.Intercept = source["Intercept"];
	        this.Timestamps = source["Timestamps"];
	        this.Series1 = source["Series1"];
	        this.Series2 = source["Series2"];
	        this.NormSeries1 = source["NormSeries1"];
	        this.NormSeries2 = source["NormSeries2"];
	        this.LagProfile = this.convertValues(source["LagProfile"], CorrelationLagPoint);
	        this.VarMatrix = this.convertValues(source["VarMatrix"], CorrelationMatrixCell);
	        this.FeatureImportances = this.convertValues(source["FeatureImportances"], CorrelationFeatureImportance);
	        this.RegimeResult = this.convertValues(source["RegimeResult"], CorrelationRegimeResult);
	        this.Error = source["Error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class DeviceMatchResult {
	    ModelID: string;
	    ModelName: string;
	    Vendor: string;
	    Score: number;
	    MatchedBy: string;
	    Error?: string;
	
	    static createFrom(source: any = {}) {
	        return new DeviceMatchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ModelID = source["ModelID"];
	        this.ModelName = source["ModelName"];
	        this.Vendor = source["Vendor"];
	        this.Score = source["Score"];
	        this.MatchedBy = source["MatchedBy"];
	        this.Error = source["Error"];
	    }
	}
	export class ExecResult {
	    NodeID: string;
	    NodeName: string;
	    IP: string;
	    ExitCode: number;
	    Output: string;
	    Error?: string;
	    RTTMs: number;
	    OK: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ExecResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.NodeID = source["NodeID"];
	        this.NodeName = source["NodeName"];
	        this.IP = source["IP"];
	        this.ExitCode = source["ExitCode"];
	        this.Output = source["Output"];
	        this.Error = source["Error"];
	        this.RTTMs = source["RTTMs"];
	        this.OK = source["OK"];
	    }
	}
	export class FDBTableEnt {
	    VLanID: number;
	    Port: number;
	    IfIndex: number;
	    Node: string;
	    MAC: string;
	    Vendor: string;
	
	    static createFrom(source: any = {}) {
	        return new FDBTableEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.VLanID = source["VLanID"];
	        this.Port = source["Port"];
	        this.IfIndex = source["IfIndex"];
	        this.Node = source["Node"];
	        this.MAC = source["MAC"];
	        this.Vendor = source["Vendor"];
	    }
	}
	export class NeighborLineEnt {
	    ID: string;
	    NodeID1: string;
	    PollingID1: string;
	    State1: string;
	    NodeID2: string;
	    PollingID2: string;
	    State2: string;
	    PollingID: string;
	    Width: number;
	    State: string;
	    Info: string;
	    PollingInfo?: string;
	    Port: string;
	    Auto?: boolean;
	    Status?: string;
	    Score?: number;
	    Layer?: string;
	    Evidences?: string[];
	    Confidence: string;
	    Reason: string;
	    IsLAG?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NeighborLineEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.NodeID1 = source["NodeID1"];
	        this.PollingID1 = source["PollingID1"];
	        this.State1 = source["State1"];
	        this.NodeID2 = source["NodeID2"];
	        this.PollingID2 = source["PollingID2"];
	        this.State2 = source["State2"];
	        this.PollingID = source["PollingID"];
	        this.Width = source["Width"];
	        this.State = source["State"];
	        this.Info = source["Info"];
	        this.PollingInfo = source["PollingInfo"];
	        this.Port = source["Port"];
	        this.Auto = source["Auto"];
	        this.Status = source["Status"];
	        this.Score = source["Score"];
	        this.Layer = source["Layer"];
	        this.Evidences = source["Evidences"];
	        this.Confidence = source["Confidence"];
	        this.Reason = source["Reason"];
	        this.IsLAG = source["IsLAG"];
	    }
	}
	export class FindNeighborNetworksAndLinesResp {
	    Networks: datastore.NetworkEnt[];
	    Lines: NeighborLineEnt[];
	    VirtualSwitches?: topology.VirtualSwitchProposal[];
	    DuplicateNodes?: topology.DuplicateNodeProposal[];
	    Diagnostics?: topology.CollectionDiagnostic[];
	
	    static createFrom(source: any = {}) {
	        return new FindNeighborNetworksAndLinesResp(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Networks = this.convertValues(source["Networks"], datastore.NetworkEnt);
	        this.Lines = this.convertValues(source["Lines"], NeighborLineEnt);
	        this.VirtualSwitches = this.convertValues(source["VirtualSwitches"], topology.VirtualSwitchProposal);
	        this.DuplicateNodes = this.convertValues(source["DuplicateNodes"], topology.DuplicateNodeProposal);
	        this.Diagnostics = this.convertValues(source["Diagnostics"], topology.CollectionDiagnostic);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HrProcess {
	    PID: string;
	    Name: string;
	    Type: string;
	    Status: string;
	    Path: string;
	    Param: string;
	    CPU: number;
	    Mem: number;
	
	    static createFrom(source: any = {}) {
	        return new HrProcess(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.PID = source["PID"];
	        this.Name = source["Name"];
	        this.Type = source["Type"];
	        this.Status = source["Status"];
	        this.Path = source["Path"];
	        this.Param = source["Param"];
	        this.CPU = source["CPU"];
	        this.Mem = source["Mem"];
	    }
	}
	export class HrFileSystem {
	    Index: string;
	    Type: string;
	    Mount: string;
	    Remote: string;
	    Bootable: number;
	    Access: number;
	
	    static createFrom(source: any = {}) {
	        return new HrFileSystem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Index = source["Index"];
	        this.Type = source["Type"];
	        this.Mount = source["Mount"];
	        this.Remote = source["Remote"];
	        this.Bootable = source["Bootable"];
	        this.Access = source["Access"];
	    }
	}
	export class HrDevice {
	    Index: string;
	    Type: string;
	    Descr: string;
	    Status: string;
	    Errors: string;
	
	    static createFrom(source: any = {}) {
	        return new HrDevice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Index = source["Index"];
	        this.Type = source["Type"];
	        this.Descr = source["Descr"];
	        this.Status = source["Status"];
	        this.Errors = source["Errors"];
	    }
	}
	export class HrStorage {
	    Index: string;
	    Type: string;
	    Descr: string;
	    Size: number;
	    Used: number;
	    Unit: number;
	    Rate: number;
	
	    static createFrom(source: any = {}) {
	        return new HrStorage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Index = source["Index"];
	        this.Type = source["Type"];
	        this.Descr = source["Descr"];
	        this.Size = source["Size"];
	        this.Used = source["Used"];
	        this.Unit = source["Unit"];
	        this.Rate = source["Rate"];
	    }
	}
	export class HrSystem {
	    Index: number;
	    Key: string;
	    Value: string;
	
	    static createFrom(source: any = {}) {
	        return new HrSystem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Index = source["Index"];
	        this.Key = source["Key"];
	        this.Value = source["Value"];
	    }
	}
	export class HostResourceEnt {
	    System: HrSystem[];
	    Storage: HrStorage[];
	    Device: HrDevice[];
	    FileSystem: HrFileSystem[];
	    Process: HrProcess[];
	
	    static createFrom(source: any = {}) {
	        return new HostResourceEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.System = this.convertValues(source["System"], HrSystem);
	        this.Storage = this.convertValues(source["Storage"], HrStorage);
	        this.Device = this.convertValues(source["Device"], HrDevice);
	        this.FileSystem = this.convertValues(source["FileSystem"], HrFileSystem);
	        this.Process = this.convertValues(source["Process"], HrProcess);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	
	export class MonitorDataEnt {
	    Time: number;
	    CPU: number;
	    Mem: number;
	    MyCPU: number;
	    MyMem: number;
	    Swap: number;
	    Disk: number;
	    Load: number;
	    Bytes: number;
	    Net: number;
	    Conn: number;
	    Proc: number;
	    DBSize: number;
	    HeapAlloc: number;
	    Sys: number;
	    NumGoroutine: number;
	
	    static createFrom(source: any = {}) {
	        return new MonitorDataEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.CPU = source["CPU"];
	        this.Mem = source["Mem"];
	        this.MyCPU = source["MyCPU"];
	        this.MyMem = source["MyMem"];
	        this.Swap = source["Swap"];
	        this.Disk = source["Disk"];
	        this.Load = source["Load"];
	        this.Bytes = source["Bytes"];
	        this.Net = source["Net"];
	        this.Conn = source["Conn"];
	        this.Proc = source["Proc"];
	        this.DBSize = source["DBSize"];
	        this.HeapAlloc = source["HeapAlloc"];
	        this.Sys = source["Sys"];
	        this.NumGoroutine = source["NumGoroutine"];
	    }
	}
	
	export class NwdiagCollapsedGroup {
	    ID: string;
	    PlantID: string;
	    Label: string;
	    AddressRange: string;
	    Count: number;
	    IPs: string[];
	    Kind: string;
	
	    static createFrom(source: any = {}) {
	        return new NwdiagCollapsedGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.PlantID = source["PlantID"];
	        this.Label = source["Label"];
	        this.AddressRange = source["AddressRange"];
	        this.Count = source["Count"];
	        this.IPs = source["IPs"];
	        this.Kind = source["Kind"];
	    }
	}
	export class NwdiagMember {
	    NodeID: string;
	    PlantID: string;
	    Name: string;
	    IP: string;
	    ShortIP: string;
	    Inferred: boolean;
	    IsBridge: boolean;
	    Role: string;
	    State: string;
	    Kind: string;
	
	    static createFrom(source: any = {}) {
	        return new NwdiagMember(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.NodeID = source["NodeID"];
	        this.PlantID = source["PlantID"];
	        this.Name = source["Name"];
	        this.IP = source["IP"];
	        this.ShortIP = source["ShortIP"];
	        this.Inferred = source["Inferred"];
	        this.IsBridge = source["IsBridge"];
	        this.Role = source["Role"];
	        this.State = source["State"];
	        this.Kind = source["Kind"];
	    }
	}
	export class NwdiagNode {
	    ID: string;
	    PlantID: string;
	    Name: string;
	    Kind: string;
	    Role: string;
	    State: string;
	    PrimaryIP: string;
	    MAC: string;
	    Vendor: string;
	    VLAN: number;
	    Descr: string;
	    SubnetIDs: string[];
	    IsBridge: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NwdiagNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.PlantID = source["PlantID"];
	        this.Name = source["Name"];
	        this.Kind = source["Kind"];
	        this.Role = source["Role"];
	        this.State = source["State"];
	        this.PrimaryIP = source["PrimaryIP"];
	        this.MAC = source["MAC"];
	        this.Vendor = source["Vendor"];
	        this.VLAN = source["VLAN"];
	        this.Descr = source["Descr"];
	        this.SubnetIDs = source["SubnetIDs"];
	        this.IsBridge = source["IsBridge"];
	    }
	}
	export class NwdiagSubnet {
	    ID: string;
	    PlantID: string;
	    Name: string;
	    CIDR: string;
	    VLAN: number;
	    Color: string;
	    BorderColor: string;
	    Hidden: boolean;
	    Members: NwdiagMember[];
	    Collapsed: NwdiagCollapsedGroup[];
	
	    static createFrom(source: any = {}) {
	        return new NwdiagSubnet(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.PlantID = source["PlantID"];
	        this.Name = source["Name"];
	        this.CIDR = source["CIDR"];
	        this.VLAN = source["VLAN"];
	        this.Color = source["Color"];
	        this.BorderColor = source["BorderColor"];
	        this.Hidden = source["Hidden"];
	        this.Members = this.convertValues(source["Members"], NwdiagMember);
	        this.Collapsed = this.convertValues(source["Collapsed"], NwdiagCollapsedGroup);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NwdiagModel {
	    Title: string;
	    Subnets: NwdiagSubnet[];
	    Nodes: Record<string, NwdiagNode>;
	    PlantUML: string;
	    TotalNodes: number;
	    TotalSubnets: number;
	    TotalBridges: number;
	
	    static createFrom(source: any = {}) {
	        return new NwdiagModel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Title = source["Title"];
	        this.Subnets = this.convertValues(source["Subnets"], NwdiagSubnet);
	        this.Nodes = this.convertValues(source["Nodes"], NwdiagNode, true);
	        this.PlantUML = source["PlantUML"];
	        this.TotalNodes = source["TotalNodes"];
	        this.TotalSubnets = source["TotalSubnets"];
	        this.TotalBridges = source["TotalBridges"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class NwdiagOptions {
	    PrefixLen: number;
	    GroupByVLAN: boolean;
	    IncludeARP: boolean;
	    IncludeLineBridges: boolean;
	    CollapseLeafRanges: boolean;
	    CollapseThreshold: number;
	    ShortIP: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NwdiagOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.PrefixLen = source["PrefixLen"];
	        this.GroupByVLAN = source["GroupByVLAN"];
	        this.IncludeARP = source["IncludeARP"];
	        this.IncludeLineBridges = source["IncludeLineBridges"];
	        this.CollapseLeafRanges = source["CollapseLeafRanges"];
	        this.CollapseThreshold = source["CollapseThreshold"];
	        this.ShortIP = source["ShortIP"];
	    }
	}
	
	export class SyslogAnomalyItem {
	    Time: number;
	    Host: string;
	    Tag: string;
	    Severity: number;
	    Facility: number;
	    Message: string;
	    Score: number;
	
	    static createFrom(source: any = {}) {
	        return new SyslogAnomalyItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.Host = source["Host"];
	        this.Tag = source["Tag"];
	        this.Severity = source["Severity"];
	        this.Facility = source["Facility"];
	        this.Message = source["Message"];
	        this.Score = source["Score"];
	    }
	}
	export class SyslogAnomalyResponse {
	    DurationMs: number;
	    Logs: SyslogAnomalyItem[];
	
	    static createFrom(source: any = {}) {
	        return new SyslogAnomalyResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.DurationMs = source["DurationMs"];
	        this.Logs = this.convertValues(source["Logs"], SyslogAnomalyItem);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class VPanelPortEnt {
	    Index: number;
	    State: string;
	    Name: string;
	    Speed: number;
	    OutPacktes: number;
	    OutBytes: number;
	    OutError: number;
	    InPacktes: number;
	    InBytes: number;
	    InError: number;
	    Type: number;
	    Admin: number;
	    Oper: number;
	    MAC: string;
	    LastChanged: number;
	
	    static createFrom(source: any = {}) {
	        return new VPanelPortEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Index = source["Index"];
	        this.State = source["State"];
	        this.Name = source["Name"];
	        this.Speed = source["Speed"];
	        this.OutPacktes = source["OutPacktes"];
	        this.OutBytes = source["OutBytes"];
	        this.OutError = source["OutError"];
	        this.InPacktes = source["InPacktes"];
	        this.InBytes = source["InBytes"];
	        this.InError = source["InError"];
	        this.Type = source["Type"];
	        this.Admin = source["Admin"];
	        this.Oper = source["Oper"];
	        this.MAC = source["MAC"];
	        this.LastChanged = source["LastChanged"];
	    }
	}

}

export namespace datastore {
	
	export class AIConfEnt {
	    HighThreshold: number;
	    LowThreshold: number;
	    WarnThreshold: number;
	
	    static createFrom(source: any = {}) {
	        return new AIConfEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.HighThreshold = source["HighThreshold"];
	        this.LowThreshold = source["LowThreshold"];
	        this.WarnThreshold = source["WarnThreshold"];
	    }
	}
	export class AIResult {
	    PollingID: string;
	    LastTime: number;
	    ScoreData: number[][];
	
	    static createFrom(source: any = {}) {
	        return new AIResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.PollingID = source["PollingID"];
	        this.LastTime = source["LastTime"];
	        this.ScoreData = source["ScoreData"];
	    }
	}
	export class ArpEnt {
	    IP: string;
	    MAC: string;
	    NodeID: string;
	    Vendor: string;
	    FirstTime: number;
	    LastTime: number;
	
	    static createFrom(source: any = {}) {
	        return new ArpEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.IP = source["IP"];
	        this.MAC = source["MAC"];
	        this.NodeID = source["NodeID"];
	        this.Vendor = source["Vendor"];
	        this.FirstTime = source["FirstTime"];
	        this.LastTime = source["LastTime"];
	    }
	}
	export class ArpLogEnt {
	    Time: number;
	    State: string;
	    IP: string;
	    NewMAC: string;
	    OldMAC: string;
	
	    static createFrom(source: any = {}) {
	        return new ArpLogEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.State = source["State"];
	        this.IP = source["IP"];
	        this.NewMAC = source["NewMAC"];
	        this.OldMAC = source["OldMAC"];
	    }
	}
	export class BackImageEnt {
	    X: number;
	    Y: number;
	    Width: number;
	    Height: number;
	    Path: string;
	
	    static createFrom(source: any = {}) {
	        return new BackImageEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.X = source["X"];
	        this.Y = source["Y"];
	        this.Width = source["Width"];
	        this.Height = source["Height"];
	        this.Path = source["Path"];
	    }
	}
	export class BboltLogStats {
	    syslogCount: number;
	    trapCount: number;
	    netflowCount: number;
	    sFlowCount: number;
	    sFlowCounterCount: number;
	    arpLogCount: number;
	    pollingLogCount: number;
	    totalCount: number;
	    bboltSize: number;
	    parquetSize: number;
	
	    static createFrom(source: any = {}) {
	        return new BboltLogStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.syslogCount = source["syslogCount"];
	        this.trapCount = source["trapCount"];
	        this.netflowCount = source["netflowCount"];
	        this.sFlowCount = source["sFlowCount"];
	        this.sFlowCounterCount = source["sFlowCounterCount"];
	        this.arpLogCount = source["arpLogCount"];
	        this.pollingLogCount = source["pollingLogCount"];
	        this.totalCount = source["totalCount"];
	        this.bboltSize = source["bboltSize"];
	        this.parquetSize = source["parquetSize"];
	    }
	}
	export class CertMonitorEnt {
	    ID: string;
	    State: string;
	    Target: string;
	    Port: number;
	    Subject: string;
	    Issuer: string;
	    SerialNumber: string;
	    Verify: boolean;
	    NotAfter: number;
	    NotBefore: number;
	    Version?: string;
	    KeyExchange?: string;
	    PQCKex?: boolean;
	    SignatureAlgorithm?: string;
	    PQCCert?: boolean;
	    PQCStatus?: string;
	    Error: string;
	    FirstTime: number;
	    LastTime: number;
	
	    static createFrom(source: any = {}) {
	        return new CertMonitorEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.State = source["State"];
	        this.Target = source["Target"];
	        this.Port = source["Port"];
	        this.Subject = source["Subject"];
	        this.Issuer = source["Issuer"];
	        this.SerialNumber = source["SerialNumber"];
	        this.Verify = source["Verify"];
	        this.NotAfter = source["NotAfter"];
	        this.NotBefore = source["NotBefore"];
	        this.Version = source["Version"];
	        this.KeyExchange = source["KeyExchange"];
	        this.PQCKex = source["PQCKex"];
	        this.SignatureAlgorithm = source["SignatureAlgorithm"];
	        this.PQCCert = source["PQCCert"];
	        this.PQCStatus = source["PQCStatus"];
	        this.Error = source["Error"];
	        this.FirstTime = source["FirstTime"];
	        this.LastTime = source["LastTime"];
	    }
	}
	export class ClearMapResult {
	    Nodes: number;
	    Networks: number;
	    DrawItems: number;
	    Lines: number;
	    Pollings: number;
	
	    static createFrom(source: any = {}) {
	        return new ClearMapResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Nodes = source["Nodes"];
	        this.Networks = source["Networks"];
	        this.DrawItems = source["DrawItems"];
	        this.Lines = source["Lines"];
	        this.Pollings = source["Pollings"];
	    }
	}
	export class ConfigBackupEnt {
	    ID: string;
	    NodeID: string;
	    NodeName: string;
	    Command: string;
	    Content: string;
	    Hash: string;
	    Changed: boolean;
	    DiffText?: string;
	    CreatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new ConfigBackupEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.NodeID = source["NodeID"];
	        this.NodeName = source["NodeName"];
	        this.Command = source["Command"];
	        this.Content = source["Content"];
	        this.Hash = source["Hash"];
	        this.Changed = source["Changed"];
	        this.DiffText = source["DiffText"];
	        this.CreatedAt = source["CreatedAt"];
	    }
	}
	export class CreateCAReq {
	    RootCAKeyType: string;
	    Name: string;
	    SANs: string;
	    AcmePort: number;
	    HttpBaseURL: string;
	    AcmeBaseURL: string;
	    HttpPort: number;
	    RootCATerm: number;
	    CrlInterval: number;
	    CertTerm: number;
	
	    static createFrom(source: any = {}) {
	        return new CreateCAReq(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.RootCAKeyType = source["RootCAKeyType"];
	        this.Name = source["Name"];
	        this.SANs = source["SANs"];
	        this.AcmePort = source["AcmePort"];
	        this.HttpBaseURL = source["HttpBaseURL"];
	        this.AcmeBaseURL = source["AcmeBaseURL"];
	        this.HttpPort = source["HttpPort"];
	        this.RootCATerm = source["RootCATerm"];
	        this.CrlInterval = source["CrlInterval"];
	        this.CertTerm = source["CertTerm"];
	    }
	}
	export class SensorPollingDef {
	    Name: string;
	    Type: string;
	    Mode: string;
	    Params: string;
	    Script: string;
	    Level: string;
	    Descr: string;
	
	    static createFrom(source: any = {}) {
	        return new SensorPollingDef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Name = source["Name"];
	        this.Type = source["Type"];
	        this.Mode = source["Mode"];
	        this.Params = source["Params"];
	        this.Script = source["Script"];
	        this.Level = source["Level"];
	        this.Descr = source["Descr"];
	    }
	}
	export class DetectResult {
	    RuleID: string;
	    Name: string;
	    Category: string;
	    SubType: string;
	    Icon: string;
	    Confidence: number;
	    SensorPollings: SensorPollingDef[];
	
	    static createFrom(source: any = {}) {
	        return new DetectResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.RuleID = source["RuleID"];
	        this.Name = source["Name"];
	        this.Category = source["Category"];
	        this.SubType = source["SubType"];
	        this.Icon = source["Icon"];
	        this.Confidence = source["Confidence"];
	        this.SensorPollings = this.convertValues(source["SensorPollings"], SensorPollingDef);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DevicePortDefEnt {
	    id: string;
	    label: string;
	    aliases?: string[];
	    type?: string;
	    x: number;
	    y: number;
	    row?: string;
	    coordinatesVerified?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DevicePortDefEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.aliases = source["aliases"];
	        this.type = source["type"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.row = source["row"];
	        this.coordinatesVerified = source["coordinatesVerified"];
	    }
	}
	export class DeviceImageEnt {
	    file?: string;
	
	    static createFrom(source: any = {}) {
	        return new DeviceImageEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file = source["file"];
	    }
	}
	export class DeviceSSHMatchEnt {
	    command?: string;
	    pattern?: string;
	
	    static createFrom(source: any = {}) {
	        return new DeviceSSHMatchEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.command = source["command"];
	        this.pattern = source["pattern"];
	    }
	}
	export class DeviceGNMIMatchEnt {
	    partNo?: string[];
	
	    static createFrom(source: any = {}) {
	        return new DeviceGNMIMatchEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.partNo = source["partNo"];
	    }
	}
	export class DeviceSNMPMatchEnt {
	    sysObjectIDs?: string[];
	    entPhysicalModelName?: string[];
	    sysDescr?: string[];
	    minPorts?: number;
	    maxPorts?: number;
	
	    static createFrom(source: any = {}) {
	        return new DeviceSNMPMatchEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sysObjectIDs = source["sysObjectIDs"];
	        this.entPhysicalModelName = source["entPhysicalModelName"];
	        this.sysDescr = source["sysDescr"];
	        this.minPorts = source["minPorts"];
	        this.maxPorts = source["maxPorts"];
	    }
	}
	export class DeviceMatchEnt {
	    snmp?: DeviceSNMPMatchEnt;
	    gnmi?: DeviceGNMIMatchEnt;
	    ssh?: DeviceSSHMatchEnt;
	
	    static createFrom(source: any = {}) {
	        return new DeviceMatchEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.snmp = this.convertValues(source["snmp"], DeviceSNMPMatchEnt);
	        this.gnmi = this.convertValues(source["gnmi"], DeviceGNMIMatchEnt);
	        this.ssh = this.convertValues(source["ssh"], DeviceSSHMatchEnt);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DeviceStyleEnt {
	    chassisColor?: string;
	    bezelColor?: string;
	    accentColor?: string;
	    rackEars: boolean;
	    labelText?: string;
	
	    static createFrom(source: any = {}) {
	        return new DeviceStyleEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chassisColor = source["chassisColor"];
	        this.bezelColor = source["bezelColor"];
	        this.accentColor = source["accentColor"];
	        this.rackEars = source["rackEars"];
	        this.labelText = source["labelText"];
	    }
	}
	export class DeviceCatalogEnt {
	    schemaVersion: number;
	    id: string;
	    vendor: string;
	    model: string;
	    category?: string;
	    rackUnits?: number;
	    aspectRatio?: number;
	    style?: DeviceStyleEnt;
	    match?: DeviceMatchEnt;
	    image?: DeviceImageEnt;
	    ports?: DevicePortDefEnt[];
	    source?: string;
	    hasImage?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DeviceCatalogEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemaVersion = source["schemaVersion"];
	        this.id = source["id"];
	        this.vendor = source["vendor"];
	        this.model = source["model"];
	        this.category = source["category"];
	        this.rackUnits = source["rackUnits"];
	        this.aspectRatio = source["aspectRatio"];
	        this.style = this.convertValues(source["style"], DeviceStyleEnt);
	        this.match = this.convertValues(source["match"], DeviceMatchEnt);
	        this.image = this.convertValues(source["image"], DeviceImageEnt);
	        this.ports = this.convertValues(source["ports"], DevicePortDefEnt);
	        this.source = source["source"];
	        this.hasImage = source["hasImage"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	
	
	
	export class SnmpConfEnt {
	    SnmpMode: string;
	    Community: string;
	    SnmpUser: string;
	    SnmpPassword: string;
	
	    static createFrom(source: any = {}) {
	        return new SnmpConfEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.SnmpMode = source["SnmpMode"];
	        this.Community = source["Community"];
	        this.SnmpUser = source["SnmpUser"];
	        this.SnmpPassword = source["SnmpPassword"];
	    }
	}
	export class DiscoverConfEnt {
	    StartIP: string;
	    EndIP: string;
	    Timeout: number;
	    Retry: number;
	    X: number;
	    Y: number;
	    AddPolling: boolean;
	    PortScan: boolean;
	    ReCheck: boolean;
	    AddNetwork: boolean;
	    AutoDetect: boolean;
	    AutoDetectAI: boolean;
	    AutoLine: number;
	    AutoLayout: number;
	    SnmpConfigs: SnmpConfEnt[];
	    Mode: string;
	    SeedIPs: string;
	    MaxDepth: number;
	    MaxNodes: number;
	    AllowedCIDRs: string;
	    UseActiveProbe: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DiscoverConfEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.StartIP = source["StartIP"];
	        this.EndIP = source["EndIP"];
	        this.Timeout = source["Timeout"];
	        this.Retry = source["Retry"];
	        this.X = source["X"];
	        this.Y = source["Y"];
	        this.AddPolling = source["AddPolling"];
	        this.PortScan = source["PortScan"];
	        this.ReCheck = source["ReCheck"];
	        this.AddNetwork = source["AddNetwork"];
	        this.AutoDetect = source["AutoDetect"];
	        this.AutoDetectAI = source["AutoDetectAI"];
	        this.AutoLine = source["AutoLine"];
	        this.AutoLayout = source["AutoLayout"];
	        this.SnmpConfigs = this.convertValues(source["SnmpConfigs"], SnmpConfEnt);
	        this.Mode = source["Mode"];
	        this.SeedIPs = source["SeedIPs"];
	        this.MaxDepth = source["MaxDepth"];
	        this.MaxNodes = source["MaxNodes"];
	        this.AllowedCIDRs = source["AllowedCIDRs"];
	        this.UseActiveProbe = source["UseActiveProbe"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DrawItemEnt {
	    ID: string;
	    Type: number;
	    X: number;
	    Y: number;
	    W: number;
	    H: number;
	    Color: string;
	    Path: string;
	    Text: string;
	    Size: number;
	    PollingID: string;
	    VarName: string;
	    Format: string;
	    Value: number;
	    Scale: number;
	    Cond: number;
	    Values: number[];
	    FormattedText?: string;
	
	    static createFrom(source: any = {}) {
	        return new DrawItemEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Type = source["Type"];
	        this.X = source["X"];
	        this.Y = source["Y"];
	        this.W = source["W"];
	        this.H = source["H"];
	        this.Color = source["Color"];
	        this.Path = source["Path"];
	        this.Text = source["Text"];
	        this.Size = source["Size"];
	        this.PollingID = source["PollingID"];
	        this.VarName = source["VarName"];
	        this.Format = source["Format"];
	        this.Value = source["Value"];
	        this.Scale = source["Scale"];
	        this.Cond = source["Cond"];
	        this.Values = source["Values"];
	        this.FormattedText = source["FormattedText"];
	    }
	}
	export class EventLogEnt {
	    Time: number;
	    Type: string;
	    Level: string;
	    NodeName: string;
	    NodeID: string;
	    Event: string;
	    LastLevel: string;
	    Downtime?: number;
	
	    static createFrom(source: any = {}) {
	        return new EventLogEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.Type = source["Type"];
	        this.Level = source["Level"];
	        this.NodeName = source["NodeName"];
	        this.NodeID = source["NodeID"];
	        this.Event = source["Event"];
	        this.LastLevel = source["LastLevel"];
	        this.Downtime = source["Downtime"];
	    }
	}
	export class IconEnt {
	    Name: string;
	    Icon: string;
	    Code: number;
	
	    static createFrom(source: any = {}) {
	        return new IconEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Name = source["Name"];
	        this.Icon = source["Icon"];
	        this.Code = source["Code"];
	    }
	}
	export class LineEnt {
	    ID: string;
	    NodeID1: string;
	    PollingID1: string;
	    State1: string;
	    NodeID2: string;
	    PollingID2: string;
	    State2: string;
	    PollingID: string;
	    Width: number;
	    State: string;
	    Info: string;
	    PollingInfo?: string;
	    Port: string;
	    Auto?: boolean;
	    Status?: string;
	    Score?: number;
	    Layer?: string;
	    Evidences?: string[];
	
	    static createFrom(source: any = {}) {
	        return new LineEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.NodeID1 = source["NodeID1"];
	        this.PollingID1 = source["PollingID1"];
	        this.State1 = source["State1"];
	        this.NodeID2 = source["NodeID2"];
	        this.PollingID2 = source["PollingID2"];
	        this.State2 = source["State2"];
	        this.PollingID = source["PollingID"];
	        this.Width = source["Width"];
	        this.State = source["State"];
	        this.Info = source["Info"];
	        this.PollingInfo = source["PollingInfo"];
	        this.Port = source["Port"];
	        this.Auto = source["Auto"];
	        this.Status = source["Status"];
	        this.Score = source["Score"];
	        this.Layer = source["Layer"];
	        this.Evidences = source["Evidences"];
	    }
	}
	export class LocConfEnt {
	    Style: string;
	    Center: string;
	    Zoom: number;
	    IconSize: number;
	
	    static createFrom(source: any = {}) {
	        return new LocConfEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Style = source["Style"];
	        this.Center = source["Center"];
	        this.Zoom = source["Zoom"];
	        this.IconSize = source["IconSize"];
	    }
	}
	export class MIBInfo {
	    OID: string;
	    Status: string;
	    Type: string;
	    Enum: string;
	    Defval: string;
	    Units: string;
	    Index: string;
	    Description: string;
	    EnumMap: Record<number, string>;
	    Hint: string;
	
	    static createFrom(source: any = {}) {
	        return new MIBInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.OID = source["OID"];
	        this.Status = source["Status"];
	        this.Type = source["Type"];
	        this.Enum = source["Enum"];
	        this.Defval = source["Defval"];
	        this.Units = source["Units"];
	        this.Index = source["Index"];
	        this.Description = source["Description"];
	        this.EnumMap = source["EnumMap"];
	        this.Hint = source["Hint"];
	    }
	}
	export class MIBModuleEnt {
	    Type: string;
	    File: string;
	    Name: string;
	    Error: string;
	
	    static createFrom(source: any = {}) {
	        return new MIBModuleEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Type = source["Type"];
	        this.File = source["File"];
	        this.Name = source["Name"];
	        this.Error = source["Error"];
	    }
	}
	export class MIBTreeEnt {
	    oid: string;
	    name: string;
	    MIBInfo?: MIBInfo;
	    children: MIBTreeEnt[];
	
	    static createFrom(source: any = {}) {
	        return new MIBTreeEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.oid = source["oid"];
	        this.name = source["name"];
	        this.MIBInfo = this.convertValues(source["MIBInfo"], MIBInfo);
	        this.children = this.convertValues(source["children"], MIBTreeEnt);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MapConfEnt {
	    MapName: string;
	    PollInt: number;
	    Timeout: number;
	    Retry: number;
	    LogDays: number;
	    SnmpMode: string;
	    Community: string;
	    SnmpUser: string;
	    SnmpPassword: string;
	    EnableSyslogd: boolean;
	    EnableTrapd: boolean;
	    EnableArpWatch: boolean;
	    EnableNetflowd: boolean;
	    EnableSshd: boolean;
	    EnableSFlowd: boolean;
	    EnableTcpd: boolean;
	    EnableOTel: boolean;
	    EnableMqtt: boolean;
	    Mqtt2Syslog: boolean;
	    MCPTransport: string;
	    MCPEndpoint: string;
	    MCPToken: string;
	    MCPFrom: string;
	    IconSize: number;
	    MapSize: number;
	    ArpWatchRange: string;
	    ArpTimeout: number;
	    OTelRetention: number;
	    OTelFrom: string;
	    LLMProvider: string;
	    LLMBaseURL: string;
	    LLMAPIKey: string;
	    LLMModel: string;
	    LogFormat: string;
	
	    static createFrom(source: any = {}) {
	        return new MapConfEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.MapName = source["MapName"];
	        this.PollInt = source["PollInt"];
	        this.Timeout = source["Timeout"];
	        this.Retry = source["Retry"];
	        this.LogDays = source["LogDays"];
	        this.SnmpMode = source["SnmpMode"];
	        this.Community = source["Community"];
	        this.SnmpUser = source["SnmpUser"];
	        this.SnmpPassword = source["SnmpPassword"];
	        this.EnableSyslogd = source["EnableSyslogd"];
	        this.EnableTrapd = source["EnableTrapd"];
	        this.EnableArpWatch = source["EnableArpWatch"];
	        this.EnableNetflowd = source["EnableNetflowd"];
	        this.EnableSshd = source["EnableSshd"];
	        this.EnableSFlowd = source["EnableSFlowd"];
	        this.EnableTcpd = source["EnableTcpd"];
	        this.EnableOTel = source["EnableOTel"];
	        this.EnableMqtt = source["EnableMqtt"];
	        this.Mqtt2Syslog = source["Mqtt2Syslog"];
	        this.MCPTransport = source["MCPTransport"];
	        this.MCPEndpoint = source["MCPEndpoint"];
	        this.MCPToken = source["MCPToken"];
	        this.MCPFrom = source["MCPFrom"];
	        this.IconSize = source["IconSize"];
	        this.MapSize = source["MapSize"];
	        this.ArpWatchRange = source["ArpWatchRange"];
	        this.ArpTimeout = source["ArpTimeout"];
	        this.OTelRetention = source["OTelRetention"];
	        this.OTelFrom = source["OTelFrom"];
	        this.LLMProvider = source["LLMProvider"];
	        this.LLMBaseURL = source["LLMBaseURL"];
	        this.LLMAPIKey = source["LLMAPIKey"];
	        this.LLMModel = source["LLMModel"];
	        this.LogFormat = source["LogFormat"];
	    }
	}
	export class MqttStatEnt {
	    ID: string;
	    State: string;
	    ClientID: string;
	    Topic: string;
	    Remote: string;
	    Count: number;
	    Bytes: number;
	    First: number;
	    Last: number;
	    Value: string;
	
	    static createFrom(source: any = {}) {
	        return new MqttStatEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.State = source["State"];
	        this.ClientID = source["ClientID"];
	        this.Topic = source["Topic"];
	        this.Remote = source["Remote"];
	        this.Count = source["Count"];
	        this.Bytes = source["Bytes"];
	        this.First = source["First"];
	        this.Last = source["Last"];
	        this.Value = source["Value"];
	    }
	}
	export class NetFlowEnt {
	    Time: number;
	    SrcAddr: string;
	    SrcPort: number;
	    SrcLoc: string;
	    SrcMAC: string;
	    DstAddr: string;
	    DstPort: number;
	    DstLoc: string;
	    DstMAC: string;
	    Bytes: number;
	    Packets: number;
	    TCPFlags: string;
	    Protocol: string;
	    ToS: number;
	    Start: number;
	    End: number;
	    Dur: number;
	
	    static createFrom(source: any = {}) {
	        return new NetFlowEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.SrcAddr = source["SrcAddr"];
	        this.SrcPort = source["SrcPort"];
	        this.SrcLoc = source["SrcLoc"];
	        this.SrcMAC = source["SrcMAC"];
	        this.DstAddr = source["DstAddr"];
	        this.DstPort = source["DstPort"];
	        this.DstLoc = source["DstLoc"];
	        this.DstMAC = source["DstMAC"];
	        this.Bytes = source["Bytes"];
	        this.Packets = source["Packets"];
	        this.TCPFlags = source["TCPFlags"];
	        this.Protocol = source["Protocol"];
	        this.ToS = source["ToS"];
	        this.Start = source["Start"];
	        this.End = source["End"];
	        this.Dur = source["Dur"];
	    }
	}
	export class PortEnt {
	    ID: string;
	    Name: string;
	    Polling: string;
	    Index: string;
	    X: number;
	    Y: number;
	    State: string;
	    IsLAG?: boolean;
	    LAGMembers?: string[];
	    VLAN?: number;
	
	    static createFrom(source: any = {}) {
	        return new PortEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Polling = source["Polling"];
	        this.Index = source["Index"];
	        this.X = source["X"];
	        this.Y = source["Y"];
	        this.State = source["State"];
	        this.IsLAG = source["IsLAG"];
	        this.LAGMembers = source["LAGMembers"];
	        this.VLAN = source["VLAN"];
	    }
	}
	export class NetworkEnt {
	    ID: string;
	    Name: string;
	    Descr: string;
	    IP: string;
	    SnmpMode: string;
	    Community: string;
	    User: string;
	    Password: string;
	    SnmpPort: number;
	    GNMIPort?: string;
	    GNMIEncoding?: string;
	    GNMIUser?: string;
	    GNMIPassword?: string;
	    SSHUser?: string;
	    SSHPassword?: string;
	    PublicKey?: string;
	    URL: string;
	    ArpWatch: boolean;
	    Unmanaged: boolean;
	    HPorts: number;
	    X: number;
	    Y: number;
	    W: number;
	    H: number;
	    SystemID: string;
	    Error: string;
	    LLDP: boolean;
	    Ports: PortEnt[];
	    PosLocked?: boolean;
	    Role?: string;
	    AltIPs?: string[];
	    AltMACs?: string[];
	    SerialNumber?: string;
	    VLAN?: number;
	    IsSTPRoot?: boolean;
	    STPRootID?: string;
	    DisplayMode?: string;
	    DeviceModelID?: string;
	    ImageWidth?: number;
	
	    static createFrom(source: any = {}) {
	        return new NetworkEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Descr = source["Descr"];
	        this.IP = source["IP"];
	        this.SnmpMode = source["SnmpMode"];
	        this.Community = source["Community"];
	        this.User = source["User"];
	        this.Password = source["Password"];
	        this.SnmpPort = source["SnmpPort"];
	        this.GNMIPort = source["GNMIPort"];
	        this.GNMIEncoding = source["GNMIEncoding"];
	        this.GNMIUser = source["GNMIUser"];
	        this.GNMIPassword = source["GNMIPassword"];
	        this.SSHUser = source["SSHUser"];
	        this.SSHPassword = source["SSHPassword"];
	        this.PublicKey = source["PublicKey"];
	        this.URL = source["URL"];
	        this.ArpWatch = source["ArpWatch"];
	        this.Unmanaged = source["Unmanaged"];
	        this.HPorts = source["HPorts"];
	        this.X = source["X"];
	        this.Y = source["Y"];
	        this.W = source["W"];
	        this.H = source["H"];
	        this.SystemID = source["SystemID"];
	        this.Error = source["Error"];
	        this.LLDP = source["LLDP"];
	        this.Ports = this.convertValues(source["Ports"], PortEnt);
	        this.PosLocked = source["PosLocked"];
	        this.Role = source["Role"];
	        this.AltIPs = source["AltIPs"];
	        this.AltMACs = source["AltMACs"];
	        this.SerialNumber = source["SerialNumber"];
	        this.VLAN = source["VLAN"];
	        this.IsSTPRoot = source["IsSTPRoot"];
	        this.STPRootID = source["STPRootID"];
	        this.DisplayMode = source["DisplayMode"];
	        this.DeviceModelID = source["DeviceModelID"];
	        this.ImageWidth = source["ImageWidth"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NodeEnt {
	    ID: string;
	    Name: string;
	    Descr: string;
	    Icon: string;
	    Image: string;
	    State: string;
	    X: number;
	    Y: number;
	    IP: string;
	    MAC: string;
	    Vendor: string;
	    SnmpMode: string;
	    Community: string;
	    User: string;
	    SSHUser: string;
	    SSHPassword?: string;
	    Password: string;
	    GNMIPort: string;
	    GNMIEncoding: string;
	    GNMIUser: string;
	    GNMIPassword: string;
	    PublicKey: string;
	    URL: string;
	    AddrMode: string;
	    AutoAck: boolean;
	    Loc: string;
	    SnmpPort: number;
	    PosLocked?: boolean;
	    Role?: string;
	    AltIPs?: string[];
	    AltMACs?: string[];
	    SerialNumber?: string;
	    VLAN?: number;
	
	    static createFrom(source: any = {}) {
	        return new NodeEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Descr = source["Descr"];
	        this.Icon = source["Icon"];
	        this.Image = source["Image"];
	        this.State = source["State"];
	        this.X = source["X"];
	        this.Y = source["Y"];
	        this.IP = source["IP"];
	        this.MAC = source["MAC"];
	        this.Vendor = source["Vendor"];
	        this.SnmpMode = source["SnmpMode"];
	        this.Community = source["Community"];
	        this.User = source["User"];
	        this.SSHUser = source["SSHUser"];
	        this.SSHPassword = source["SSHPassword"];
	        this.Password = source["Password"];
	        this.GNMIPort = source["GNMIPort"];
	        this.GNMIEncoding = source["GNMIEncoding"];
	        this.GNMIUser = source["GNMIUser"];
	        this.GNMIPassword = source["GNMIPassword"];
	        this.PublicKey = source["PublicKey"];
	        this.URL = source["URL"];
	        this.AddrMode = source["AddrMode"];
	        this.AutoAck = source["AutoAck"];
	        this.Loc = source["Loc"];
	        this.SnmpPort = source["SnmpPort"];
	        this.PosLocked = source["PosLocked"];
	        this.Role = source["Role"];
	        this.AltIPs = source["AltIPs"];
	        this.AltMACs = source["AltMACs"];
	        this.SerialNumber = source["SerialNumber"];
	        this.VLAN = source["VLAN"];
	    }
	}
	export class NotifyConfEnt {
	    Provider: string;
	    MailServer: string;
	    InsecureSkipVerify: boolean;
	    User: string;
	    Password: string;
	    MailTo: string;
	    MailFrom: string;
	    Subject: string;
	    Interval: number;
	    Level: string;
	    Report: boolean;
	    LLMSummary: boolean;
	    NotifyRepair: boolean;
	    CheckDependency: boolean;
	    ExecCmd: string;
	    BeepHigh: string;
	    BeepLow: string;
	    WebHookNotify: string;
	    WebHookReport: string;
	    ClientID: string;
	    ClientSecret: string;
	    MSTenant: string;
	
	    static createFrom(source: any = {}) {
	        return new NotifyConfEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Provider = source["Provider"];
	        this.MailServer = source["MailServer"];
	        this.InsecureSkipVerify = source["InsecureSkipVerify"];
	        this.User = source["User"];
	        this.Password = source["Password"];
	        this.MailTo = source["MailTo"];
	        this.MailFrom = source["MailFrom"];
	        this.Subject = source["Subject"];
	        this.Interval = source["Interval"];
	        this.Level = source["Level"];
	        this.Report = source["Report"];
	        this.LLMSummary = source["LLMSummary"];
	        this.NotifyRepair = source["NotifyRepair"];
	        this.CheckDependency = source["CheckDependency"];
	        this.ExecCmd = source["ExecCmd"];
	        this.BeepHigh = source["BeepHigh"];
	        this.BeepLow = source["BeepLow"];
	        this.WebHookNotify = source["WebHookNotify"];
	        this.WebHookReport = source["WebHookReport"];
	        this.ClientID = source["ClientID"];
	        this.ClientSecret = source["ClientSecret"];
	        this.MSTenant = source["MSTenant"];
	    }
	}
	export class OTelMetricDataPointEnt {
	    Start: number;
	    Time: number;
	    Attributes: string[];
	    Count: number;
	    BucketCounts: number[];
	    ExplicitBounds: number[];
	    Sum: number;
	    Min: number;
	    Max: number;
	    Gauge: number;
	    Positive: number[];
	    Negative: number[];
	    Scale: number;
	    ZeroCount: number;
	    ZeroThreshold: number;
	    Index: number;
	
	    static createFrom(source: any = {}) {
	        return new OTelMetricDataPointEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Start = source["Start"];
	        this.Time = source["Time"];
	        this.Attributes = source["Attributes"];
	        this.Count = source["Count"];
	        this.BucketCounts = source["BucketCounts"];
	        this.ExplicitBounds = source["ExplicitBounds"];
	        this.Sum = source["Sum"];
	        this.Min = source["Min"];
	        this.Max = source["Max"];
	        this.Gauge = source["Gauge"];
	        this.Positive = source["Positive"];
	        this.Negative = source["Negative"];
	        this.Scale = source["Scale"];
	        this.ZeroCount = source["ZeroCount"];
	        this.ZeroThreshold = source["ZeroThreshold"];
	        this.Index = source["Index"];
	    }
	}
	export class OTelMetricEnt {
	    Host: string;
	    Service: string;
	    Scope: string;
	    Name: string;
	    Type: string;
	    Description: string;
	    Unit: string;
	    DataPoints: OTelMetricDataPointEnt[];
	    Count: number;
	    First: number;
	    Last: number;
	
	    static createFrom(source: any = {}) {
	        return new OTelMetricEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Host = source["Host"];
	        this.Service = source["Service"];
	        this.Scope = source["Scope"];
	        this.Name = source["Name"];
	        this.Type = source["Type"];
	        this.Description = source["Description"];
	        this.Unit = source["Unit"];
	        this.DataPoints = this.convertValues(source["DataPoints"], OTelMetricDataPointEnt);
	        this.Count = source["Count"];
	        this.First = source["First"];
	        this.Last = source["Last"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class OTelTraceSpanEnt {
	    SpanID: string;
	    ParentSpanID: string;
	    Host: string;
	    Service: string;
	    Scope: string;
	    Name: string;
	    Start: number;
	    End: number;
	    Dur: number;
	    Attributes: string[];
	
	    static createFrom(source: any = {}) {
	        return new OTelTraceSpanEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.SpanID = source["SpanID"];
	        this.ParentSpanID = source["ParentSpanID"];
	        this.Host = source["Host"];
	        this.Service = source["Service"];
	        this.Scope = source["Scope"];
	        this.Name = source["Name"];
	        this.Start = source["Start"];
	        this.End = source["End"];
	        this.Dur = source["Dur"];
	        this.Attributes = source["Attributes"];
	    }
	}
	export class OTelTraceEnt {
	    Bucket: string;
	    TraceID: string;
	    Start: number;
	    End: number;
	    Dur: number;
	    Spans: OTelTraceSpanEnt[];
	    Last: number;
	
	    static createFrom(source: any = {}) {
	        return new OTelTraceEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Bucket = source["Bucket"];
	        this.TraceID = source["TraceID"];
	        this.Start = source["Start"];
	        this.End = source["End"];
	        this.Dur = source["Dur"];
	        this.Spans = this.convertValues(source["Spans"], OTelTraceSpanEnt);
	        this.Last = source["Last"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class PKIControlEnt {
	    AcmeBaseURL: string;
	    EnableAcme: boolean;
	    EnableHttp: boolean;
	    AcmeStatus: string;
	    HttpStatus: string;
	    CrlInterval: number;
	    CertTerm: number;
	
	    static createFrom(source: any = {}) {
	        return new PKIControlEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.AcmeBaseURL = source["AcmeBaseURL"];
	        this.EnableAcme = source["EnableAcme"];
	        this.EnableHttp = source["EnableHttp"];
	        this.AcmeStatus = source["AcmeStatus"];
	        this.HttpStatus = source["HttpStatus"];
	        this.CrlInterval = source["CrlInterval"];
	        this.CertTerm = source["CertTerm"];
	    }
	}
	export class PollingEnt {
	    ID: string;
	    Name: string;
	    NodeID: string;
	    Type: string;
	    Mode: string;
	    Params: string;
	    Filter: string;
	    Extractor: string;
	    Script: string;
	    Level: string;
	    PollInt: number;
	    Timeout: number;
	    Retry: number;
	    LogMode: number;
	    NextTime: number;
	    LastTime: number;
	    Result: Record<string, any>;
	    State: string;
	    FailAction: string;
	    RepairAction: string;
	    AIMode: string;
	    VectorCols: string;
	    MqttURL: string;
	    MqttTopic: string;
	    MqttCols: string;
	    FailTime: number;
	    FailTolerance: number;
	    RepairTolerance: number;
	    PendingState?: string;
	    PendingSince?: number;
	
	    static createFrom(source: any = {}) {
	        return new PollingEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.NodeID = source["NodeID"];
	        this.Type = source["Type"];
	        this.Mode = source["Mode"];
	        this.Params = source["Params"];
	        this.Filter = source["Filter"];
	        this.Extractor = source["Extractor"];
	        this.Script = source["Script"];
	        this.Level = source["Level"];
	        this.PollInt = source["PollInt"];
	        this.Timeout = source["Timeout"];
	        this.Retry = source["Retry"];
	        this.LogMode = source["LogMode"];
	        this.NextTime = source["NextTime"];
	        this.LastTime = source["LastTime"];
	        this.Result = source["Result"];
	        this.State = source["State"];
	        this.FailAction = source["FailAction"];
	        this.RepairAction = source["RepairAction"];
	        this.AIMode = source["AIMode"];
	        this.VectorCols = source["VectorCols"];
	        this.MqttURL = source["MqttURL"];
	        this.MqttTopic = source["MqttTopic"];
	        this.MqttCols = source["MqttCols"];
	        this.FailTime = source["FailTime"];
	        this.FailTolerance = source["FailTolerance"];
	        this.RepairTolerance = source["RepairTolerance"];
	        this.PendingState = source["PendingState"];
	        this.PendingSince = source["PendingSince"];
	    }
	}
	export class PollingLogEnt {
	    Time: number;
	    PollingID: string;
	    State: string;
	    Result: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new PollingLogEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.PollingID = source["PollingID"];
	        this.State = source["State"];
	        this.Result = source["Result"];
	    }
	}
	export class PollingTemplateEnt {
	    ID: number;
	    Name: string;
	    Level: string;
	    Type: string;
	    Mode: string;
	    Params: string;
	    Filter: string;
	    Extractor: string;
	    Script: string;
	    Descr: string;
	    AutoParam: string;
	    LogMode?: number;
	    FailTolerance?: number;
	    RepairTolerance?: number;
	
	    static createFrom(source: any = {}) {
	        return new PollingTemplateEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Level = source["Level"];
	        this.Type = source["Type"];
	        this.Mode = source["Mode"];
	        this.Params = source["Params"];
	        this.Filter = source["Filter"];
	        this.Extractor = source["Extractor"];
	        this.Script = source["Script"];
	        this.Descr = source["Descr"];
	        this.AutoParam = source["AutoParam"];
	        this.LogMode = source["LogMode"];
	        this.FailTolerance = source["FailTolerance"];
	        this.RepairTolerance = source["RepairTolerance"];
	    }
	}
	
	export class SFlowCounterEnt {
	    Time: number;
	    Remote: string;
	    Type: string;
	    Data: string;
	
	    static createFrom(source: any = {}) {
	        return new SFlowCounterEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.Remote = source["Remote"];
	        this.Type = source["Type"];
	        this.Data = source["Data"];
	    }
	}
	export class SFlowEnt {
	    Time: number;
	    SrcAddr: string;
	    SrcPort: number;
	    SrcLoc: string;
	    SrcMAC: string;
	    DstAddr: string;
	    DstPort: number;
	    DstLoc: string;
	    DstMAC: string;
	    Bytes: number;
	    TCPFlags: string;
	    Protocol: string;
	    Reason: number;
	
	    static createFrom(source: any = {}) {
	        return new SFlowEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.SrcAddr = source["SrcAddr"];
	        this.SrcPort = source["SrcPort"];
	        this.SrcLoc = source["SrcLoc"];
	        this.SrcMAC = source["SrcMAC"];
	        this.DstAddr = source["DstAddr"];
	        this.DstPort = source["DstPort"];
	        this.DstLoc = source["DstLoc"];
	        this.DstMAC = source["DstMAC"];
	        this.Bytes = source["Bytes"];
	        this.TCPFlags = source["TCPFlags"];
	        this.Protocol = source["Protocol"];
	        this.Reason = source["Reason"];
	    }
	}
	export class SensorMonitorEnt {
	    Time: number;
	    CPU: number;
	    Mem: number;
	    Load: number;
	    Process: number;
	    Recv: number;
	    Sent: number;
	    TxSpeed: number;
	    RxSpeed: number;
	
	    static createFrom(source: any = {}) {
	        return new SensorMonitorEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.CPU = source["CPU"];
	        this.Mem = source["Mem"];
	        this.Load = source["Load"];
	        this.Process = source["Process"];
	        this.Recv = source["Recv"];
	        this.Sent = source["Sent"];
	        this.TxSpeed = source["TxSpeed"];
	        this.RxSpeed = source["RxSpeed"];
	    }
	}
	export class SensorStatsEnt {
	    Time: number;
	    Total: number;
	    Count: number;
	    PS: number;
	    Send: number;
	    LastSend: number;
	
	    static createFrom(source: any = {}) {
	        return new SensorStatsEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.Total = source["Total"];
	        this.Count = source["Count"];
	        this.PS = source["PS"];
	        this.Send = source["Send"];
	        this.LastSend = source["LastSend"];
	    }
	}
	export class SensorEnt {
	    ID: string;
	    Host: string;
	    Type: string;
	    Param: string;
	    Total: number;
	    Send: number;
	    State: string;
	    Ignore: boolean;
	    Stats?: SensorStatsEnt[];
	    Monitors?: SensorMonitorEnt[];
	    StatsLen: number;
	    MonitorsLen: number;
	    FirstTime: number;
	    LastTime: number;
	
	    static createFrom(source: any = {}) {
	        return new SensorEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Host = source["Host"];
	        this.Type = source["Type"];
	        this.Param = source["Param"];
	        this.Total = source["Total"];
	        this.Send = source["Send"];
	        this.State = source["State"];
	        this.Ignore = source["Ignore"];
	        this.Stats = this.convertValues(source["Stats"], SensorStatsEnt);
	        this.Monitors = this.convertValues(source["Monitors"], SensorMonitorEnt);
	        this.StatsLen = source["StatsLen"];
	        this.MonitorsLen = source["MonitorsLen"];
	        this.FirstTime = source["FirstTime"];
	        this.LastTime = source["LastTime"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	export class SyslogEnt {
	    Time: number;
	    Level: string;
	    Host: string;
	    Type: string;
	    Tag: string;
	    Message: string;
	    Severity: number;
	    Facility: number;
	
	    static createFrom(source: any = {}) {
	        return new SyslogEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.Level = source["Level"];
	        this.Host = source["Host"];
	        this.Type = source["Type"];
	        this.Tag = source["Tag"];
	        this.Message = source["Message"];
	        this.Severity = source["Severity"];
	        this.Facility = source["Facility"];
	    }
	}
	export class TrapEnt {
	    Time: number;
	    FromAddress: string;
	    TrapType: string;
	    Variables: string;
	
	    static createFrom(source: any = {}) {
	        return new TrapEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.FromAddress = source["FromAddress"];
	        this.TrapType = source["TrapType"];
	        this.Variables = source["Variables"];
	    }
	}

}

export namespace discover {
	
	export class DiscoverStat {
	    Running: boolean;
	    Mode: string;
	    Phase: string;
	    Total: number;
	    Sent: number;
	    Found: number;
	    Snmp: number;
	    Web: number;
	    Mail: number;
	    SSH: number;
	    File: number;
	    RDP: number;
	    LDAP: number;
	    Wait: number;
	    Depth: number;
	    MaxDepth: number;
	    MaxNodes: number;
	    StartTime: number;
	    Now: number;
	
	    static createFrom(source: any = {}) {
	        return new DiscoverStat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Running = source["Running"];
	        this.Mode = source["Mode"];
	        this.Phase = source["Phase"];
	        this.Total = source["Total"];
	        this.Sent = source["Sent"];
	        this.Found = source["Found"];
	        this.Snmp = source["Snmp"];
	        this.Web = source["Web"];
	        this.Mail = source["Mail"];
	        this.SSH = source["SSH"];
	        this.File = source["File"];
	        this.RDP = source["RDP"];
	        this.LDAP = source["LDAP"];
	        this.Wait = source["Wait"];
	        this.Depth = source["Depth"];
	        this.MaxDepth = source["MaxDepth"];
	        this.MaxNodes = source["MaxNodes"];
	        this.StartTime = source["StartTime"];
	        this.Now = source["Now"];
	    }
	}

}

export namespace main {
	
	export class AIHardwareStatus {
	    acceleration: string;
	    detail: string;
	    model_dir: string;
	    lib_dir: string;
	    wgpu_lib_path: string;
	    has_gpu_lib: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AIHardwareStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.acceleration = source["acceleration"];
	        this.detail = source["detail"];
	        this.model_dir = source["model_dir"];
	        this.lib_dir = source["lib_dir"];
	        this.wgpu_lib_path = source["wgpu_lib_path"];
	        this.has_gpu_lib = source["has_gpu_lib"];
	    }
	}
	export class AIList {
	    ID: string;
	    Node: string;
	    Polling: string;
	    Score: number;
	    Count: number;
	    LastTime: number;
	
	    static createFrom(source: any = {}) {
	        return new AIList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Node = source["Node"];
	        this.Polling = source["Polling"];
	        this.Score = source["Score"];
	        this.Count = source["Count"];
	        this.LastTime = source["LastTime"];
	    }
	}
	export class AddrInfoEnt {
	    Title: string;
	    Level: string;
	    Value: string;
	
	    static createFrom(source: any = {}) {
	        return new AddrInfoEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Title = source["Title"];
	        this.Level = source["Level"];
	        this.Value = source["Value"];
	    }
	}
	export class ArpLogEnt {
	    Time: number;
	    State: string;
	    IP: string;
	    Node: string;
	    NewMAC: string;
	    NewVendor: string;
	    OldMAC: string;
	    OldVendor: string;
	
	    static createFrom(source: any = {}) {
	        return new ArpLogEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.State = source["State"];
	        this.IP = source["IP"];
	        this.Node = source["Node"];
	        this.NewMAC = source["NewMAC"];
	        this.NewVendor = source["NewVendor"];
	        this.OldMAC = source["OldMAC"];
	        this.OldVendor = source["OldVendor"];
	    }
	}
	export class CertEnt {
	    Status: string;
	    ID: string;
	    Subject: string;
	    Node: string;
	    Created: number;
	    Revoked: number;
	    Expire: number;
	    Type: string;
	
	    static createFrom(source: any = {}) {
	        return new CertEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Status = source["Status"];
	        this.ID = source["ID"];
	        this.Subject = source["Subject"];
	        this.Node = source["Node"];
	        this.Created = source["Created"];
	        this.Revoked = source["Revoked"];
	        this.Expire = source["Expire"];
	        this.Type = source["Type"];
	    }
	}
	export class ClearMapResp {
	    Deleted: datastore.ClearMapResult;
	    PollingLogsCleared: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ClearMapResp(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Deleted = this.convertValues(source["Deleted"], datastore.ClearMapResult);
	        this.PollingLogsCleared = source["PollingLogsCleared"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DeviceImagePreviewResp {
	    Path: string;
	    DataURL: string;
	    Error?: string;
	
	    static createFrom(source: any = {}) {
	        return new DeviceImagePreviewResp(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Path = source["Path"];
	        this.DataURL = source["DataURL"];
	        this.Error = source["Error"];
	    }
	}
	export class EditCertMonitorEnt {
	    ID: string;
	    Target: string;
	    Port: number;
	
	    static createFrom(source: any = {}) {
	        return new EditCertMonitorEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Target = source["Target"];
	        this.Port = source["Port"];
	    }
	}
	export class EventLogFilterEnt {
	    NodeID: string;
	    Start: string;
	    End: string;
	    EventType: string;
	    NodeName: string;
	    Event: string;
	    Level: number;
	
	    static createFrom(source: any = {}) {
	        return new EventLogFilterEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.NodeID = source["NodeID"];
	        this.Start = source["Start"];
	        this.End = source["End"];
	        this.EventType = source["EventType"];
	        this.NodeName = source["NodeName"];
	        this.Event = source["Event"];
	        this.Level = source["Level"];
	    }
	}
	export class ExportData {
	    Title: string;
	    Header: string[];
	    Data: any[][];
	    Image: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Title = source["Title"];
	        this.Header = source["Header"];
	        this.Data = source["Data"];
	        this.Image = source["Image"];
	    }
	}
	export class ModelData {
	    name?: string;
	    organization?: string;
	    version?: string;
	
	    static createFrom(source: any = {}) {
	        return new ModelData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.organization = source["organization"];
	        this.version = source["version"];
	    }
	}
	export class GNMICapEnt {
	    Version: string;
	    Encodings: string;
	    Models: ModelData[];
	
	    static createFrom(source: any = {}) {
	        return new GNMICapEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Version = source["Version"];
	        this.Encodings = source["Encodings"];
	        this.Models = this.convertValues(source["Models"], ModelData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GNMIGetEnt {
	    Path: string;
	    Value: string;
	    Index: string;
	
	    static createFrom(source: any = {}) {
	        return new GNMIGetEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Path = source["Path"];
	        this.Value = source["Value"];
	        this.Index = source["Index"];
	    }
	}
	export class IPAMSubnetBlock {
	    Subnet: string;
	    Size: number;
	    Used: number;
	    Usage: number;
	
	    static createFrom(source: any = {}) {
	        return new IPAMSubnetBlock(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Subnet = source["Subnet"];
	        this.Size = source["Size"];
	        this.Used = source["Used"];
	        this.Usage = source["Usage"];
	    }
	}
	export class IPAMRangeEnt {
	    Range: string;
	    StartIP: string;
	    EndIP: string;
	    Size: number;
	    Used: number;
	    Usage: number;
	    UsedIP: number[];
	    Subnets?: IPAMSubnetBlock[];
	
	    static createFrom(source: any = {}) {
	        return new IPAMRangeEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Range = source["Range"];
	        this.StartIP = source["StartIP"];
	        this.EndIP = source["EndIP"];
	        this.Size = source["Size"];
	        this.Used = source["Used"];
	        this.Usage = source["Usage"];
	        this.UsedIP = source["UsedIP"];
	        this.Subnets = this.convertValues(source["Subnets"], IPAMSubnetBlock);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ImportIconEnt {
	    Icons: datastore.IconEnt[];
	    Errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new ImportIconEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Icons = this.convertValues(source["Icons"], datastore.IconEnt);
	        this.Errors = source["Errors"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LLMAssistPollingResp {
	    TemplateID: number;
	    Name: string;
	    Type: string;
	    Mode: string;
	    Params: string;
	    Filter: string;
	    Extractor: string;
	    Script: string;
	    Level: string;
	    PollInt: number;
	    Timeout: number;
	    Retry: number;
	    Advice: string;
	    Error: string;
	
	    static createFrom(source: any = {}) {
	        return new LLMAssistPollingResp(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.TemplateID = source["TemplateID"];
	        this.Name = source["Name"];
	        this.Type = source["Type"];
	        this.Mode = source["Mode"];
	        this.Params = source["Params"];
	        this.Filter = source["Filter"];
	        this.Extractor = source["Extractor"];
	        this.Script = source["Script"];
	        this.Level = source["Level"];
	        this.PollInt = source["PollInt"];
	        this.Timeout = source["Timeout"];
	        this.Retry = source["Retry"];
	        this.Advice = source["Advice"];
	        this.Error = source["Error"];
	    }
	}
	export class LLMMIBSearchResp {
	    ObjectName: string;
	    OID: string;
	    Error: string;
	
	    static createFrom(source: any = {}) {
	        return new LLMMIBSearchResp(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ObjectName = source["ObjectName"];
	        this.OID = source["OID"];
	        this.Error = source["Error"];
	    }
	}
	export class LLMResp {
	    Results: string;
	    Error: string;
	
	    static createFrom(source: any = {}) {
	        return new LLMResp(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Results = source["Results"];
	        this.Error = source["Error"];
	    }
	}
	export class LogStoreInfo {
	    format: string;
	    canMigrate: boolean;
	    stats: datastore.BboltLogStats;
	
	    static createFrom(source: any = {}) {
	        return new LogStoreInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.format = source["format"];
	        this.canMigrate = source["canMigrate"];
	        this.stats = this.convertValues(source["stats"], datastore.BboltLogStats);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MibEnt {
	    Name: string;
	    Value: string;
	    OID?: string;
	    Type?: string;
	    Description?: string;
	
	    static createFrom(source: any = {}) {
	        return new MibEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Name = source["Name"];
	        this.Value = source["Value"];
	        this.OID = source["OID"];
	        this.Type = source["Type"];
	        this.Description = source["Description"];
	    }
	}
	
	export class NetFlowFilterEnt {
	    Start: string;
	    End: string;
	    Single: boolean;
	    SrcAddr: string;
	    SrcPort: number;
	    SrcLoc: string;
	    SrcMAC: string;
	    DstAddr: string;
	    DstPort: number;
	    DstLoc: string;
	    DstMAC: string;
	    Protocol: string;
	    TCPFlags: string;
	
	    static createFrom(source: any = {}) {
	        return new NetFlowFilterEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Start = source["Start"];
	        this.End = source["End"];
	        this.Single = source["Single"];
	        this.SrcAddr = source["SrcAddr"];
	        this.SrcPort = source["SrcPort"];
	        this.SrcLoc = source["SrcLoc"];
	        this.SrcMAC = source["SrcMAC"];
	        this.DstAddr = source["DstAddr"];
	        this.DstPort = source["DstPort"];
	        this.DstLoc = source["DstLoc"];
	        this.DstMAC = source["DstMAC"];
	        this.Protocol = source["Protocol"];
	        this.TCPFlags = source["TCPFlags"];
	    }
	}
	export class OTelMetricEnt {
	    Host: string;
	    Service: string;
	    Scope: string;
	    Name: string;
	    Type: string;
	    Count: number;
	    First: number;
	    Last: number;
	
	    static createFrom(source: any = {}) {
	        return new OTelMetricEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Host = source["Host"];
	        this.Service = source["Service"];
	        this.Scope = source["Scope"];
	        this.Name = source["Name"];
	        this.Type = source["Type"];
	        this.Count = source["Count"];
	        this.First = source["First"];
	        this.Last = source["Last"];
	    }
	}
	export class OTelTraceDAGLinkEnt {
	    Src: string;
	    Dst: string;
	    Count: number;
	
	    static createFrom(source: any = {}) {
	        return new OTelTraceDAGLinkEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Src = source["Src"];
	        this.Dst = source["Dst"];
	        this.Count = source["Count"];
	    }
	}
	export class OTelTraceDAGNodeEnt {
	    Name: string;
	    Count: number;
	
	    static createFrom(source: any = {}) {
	        return new OTelTraceDAGNodeEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Name = source["Name"];
	        this.Count = source["Count"];
	    }
	}
	export class OTelTraceDAGEnt {
	    Nodes: OTelTraceDAGNodeEnt[];
	    Links: OTelTraceDAGLinkEnt[];
	
	    static createFrom(source: any = {}) {
	        return new OTelTraceDAGEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Nodes = this.convertValues(source["Nodes"], OTelTraceDAGNodeEnt);
	        this.Links = this.convertValues(source["Links"], OTelTraceDAGLinkEnt);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class OTelTraceEnt {
	    Bucket: string;
	    TraceID: string;
	    Hosts: string;
	    Services: string;
	    Scopes: string;
	    Start: number;
	    End: number;
	    Dur: number;
	    NumSpan: number;
	
	    static createFrom(source: any = {}) {
	        return new OTelTraceEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Bucket = source["Bucket"];
	        this.TraceID = source["TraceID"];
	        this.Hosts = source["Hosts"];
	        this.Services = source["Services"];
	        this.Scopes = source["Scopes"];
	        this.Start = source["Start"];
	        this.End = source["End"];
	        this.Dur = source["Dur"];
	        this.NumSpan = source["NumSpan"];
	    }
	}
	export class PingReq {
	    IP: string;
	    Size: number;
	    TTL: number;
	
	    static createFrom(source: any = {}) {
	        return new PingReq(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.IP = source["IP"];
	        this.Size = source["Size"];
	        this.TTL = source["TTL"];
	    }
	}
	export class PingRes {
	    Stat: number;
	    TimeStamp: number;
	    Time: number;
	    Size: number;
	    SendTTL: number;
	    RecvTTL: number;
	    RecvSrc: string;
	    Loc: string;
	
	    static createFrom(source: any = {}) {
	        return new PingRes(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Stat = source["Stat"];
	        this.TimeStamp = source["TimeStamp"];
	        this.Time = source["Time"];
	        this.Size = source["Size"];
	        this.SendTTL = source["SendTTL"];
	        this.RecvTTL = source["RecvTTL"];
	        this.RecvSrc = source["RecvSrc"];
	        this.Loc = source["Loc"];
	    }
	}
	export class ReceiverStatusInfo {
	    port: string;
	    status: string;
	    error?: string;
	    range?: string;
	
	    static createFrom(source: any = {}) {
	        return new ReceiverStatusInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.port = source["port"];
	        this.status = source["status"];
	        this.error = source["error"];
	        this.range = source["range"];
	    }
	}
	export class SFlowCounterFilterEnt {
	    Start: string;
	    End: string;
	    Type: string;
	    Remote: string;
	
	    static createFrom(source: any = {}) {
	        return new SFlowCounterFilterEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Start = source["Start"];
	        this.End = source["End"];
	        this.Type = source["Type"];
	        this.Remote = source["Remote"];
	    }
	}
	export class SFlowFilterEnt {
	    Start: string;
	    End: string;
	    Single: boolean;
	    SrcAddr: string;
	    SrcPort: number;
	    SrcLoc: string;
	    SrcMAC: string;
	    DstAddr: string;
	    DstPort: number;
	    DstLoc: string;
	    DstMAC: string;
	    Protocol: string;
	    TCPFlags: string;
	    Reason: number;
	
	    static createFrom(source: any = {}) {
	        return new SFlowFilterEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Start = source["Start"];
	        this.End = source["End"];
	        this.Single = source["Single"];
	        this.SrcAddr = source["SrcAddr"];
	        this.SrcPort = source["SrcPort"];
	        this.SrcLoc = source["SrcLoc"];
	        this.SrcMAC = source["SrcMAC"];
	        this.DstAddr = source["DstAddr"];
	        this.DstPort = source["DstPort"];
	        this.DstLoc = source["DstLoc"];
	        this.DstMAC = source["DstMAC"];
	        this.Protocol = source["Protocol"];
	        this.TCPFlags = source["TCPFlags"];
	        this.Reason = source["Reason"];
	    }
	}
	export class SaveUserDeviceModelResp {
	    ID: string;
	    Error?: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveUserDeviceModelResp(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Error = source["Error"];
	    }
	}
	export class Settings {
	    Kiosk: boolean;
	    Lock: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Kiosk = source["Kiosk"];
	        this.Lock = source["Lock"];
	    }
	}
	export class SigmaHitItem {
	    Time: number;
	    RuleID: string;
	    Title: string;
	    Level: string;
	    Source: string;
	    LogSource: string;
	    Tags: string[];
	    Host: string;
	    Tag: string;
	    Message: string;
	    Log: string;
	    IsCompliance: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SigmaHitItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.RuleID = source["RuleID"];
	        this.Title = source["Title"];
	        this.Level = source["Level"];
	        this.Source = source["Source"];
	        this.LogSource = source["LogSource"];
	        this.Tags = source["Tags"];
	        this.Host = source["Host"];
	        this.Tag = source["Tag"];
	        this.Message = source["Message"];
	        this.Log = source["Log"];
	        this.IsCompliance = source["IsCompliance"];
	    }
	}
	export class SigmaLogSourceCount {
	    LogSource: string;
	    Count: number;
	
	    static createFrom(source: any = {}) {
	        return new SigmaLogSourceCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.LogSource = source["LogSource"];
	        this.Count = source["Count"];
	    }
	}
	export class SigmaTimelinePoint {
	    Time: number;
	    Count: number;
	    Critical: number;
	    High: number;
	    Medium: number;
	    Low: number;
	    Info: number;
	
	    static createFrom(source: any = {}) {
	        return new SigmaTimelinePoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Time = source["Time"];
	        this.Count = source["Count"];
	        this.Critical = source["Critical"];
	        this.High = source["High"];
	        this.Medium = source["Medium"];
	        this.Low = source["Low"];
	        this.Info = source["Info"];
	    }
	}
	export class SigmaTagCount {
	    Tag: string;
	    Category: string;
	    Count: number;
	
	    static createFrom(source: any = {}) {
	        return new SigmaTagCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Tag = source["Tag"];
	        this.Category = source["Category"];
	        this.Count = source["Count"];
	    }
	}
	export class SigmaRuleCount {
	    ID: string;
	    Title: string;
	    Level: string;
	    Source: string;
	    Count: number;
	    Tags: string[];
	
	    static createFrom(source: any = {}) {
	        return new SigmaRuleCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Title = source["Title"];
	        this.Level = source["Level"];
	        this.Source = source["Source"];
	        this.Count = source["Count"];
	        this.Tags = source["Tags"];
	    }
	}
	export class SigmaReportStats {
	    TotalLogs: number;
	    HitLogs: number;
	    TotalDetections: number;
	    ActiveRules: number;
	    Critical: number;
	    High: number;
	    Medium: number;
	    Low: number;
	    Informational: number;
	    ComplianceHits: number;
	    TopRules: SigmaRuleCount[];
	    TopTags: SigmaTagCount[];
	    LogSources: SigmaLogSourceCount[];
	    Timeline: SigmaTimelinePoint[];
	
	    static createFrom(source: any = {}) {
	        return new SigmaReportStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.TotalLogs = source["TotalLogs"];
	        this.HitLogs = source["HitLogs"];
	        this.TotalDetections = source["TotalDetections"];
	        this.ActiveRules = source["ActiveRules"];
	        this.Critical = source["Critical"];
	        this.High = source["High"];
	        this.Medium = source["Medium"];
	        this.Low = source["Low"];
	        this.Informational = source["Informational"];
	        this.ComplianceHits = source["ComplianceHits"];
	        this.TopRules = this.convertValues(source["TopRules"], SigmaRuleCount);
	        this.TopTags = this.convertValues(source["TopTags"], SigmaTagCount);
	        this.LogSources = this.convertValues(source["LogSources"], SigmaLogSourceCount);
	        this.Timeline = this.convertValues(source["Timeline"], SigmaTimelinePoint);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SigmaReportResult {
	    Stats: SigmaReportStats;
	    Items: SigmaHitItem[];
	
	    static createFrom(source: any = {}) {
	        return new SigmaReportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Stats = this.convertValues(source["Stats"], SigmaReportStats);
	        this.Items = this.convertValues(source["Items"], SigmaHitItem);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	export class StunInfoResult {
	    IP: string;
	    Port: number;
	    Hostname: string;
	    LocalIP: string;
	    LocalPort: number;
	    RTT: string;
	    RTTNano: number;
	    Location: string;
	    Server: string;
	    Protocol: string;
	    Error: string;
	    Entries: AddrInfoEnt[];
	
	    static createFrom(source: any = {}) {
	        return new StunInfoResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.IP = source["IP"];
	        this.Port = source["Port"];
	        this.Hostname = source["Hostname"];
	        this.LocalIP = source["LocalIP"];
	        this.LocalPort = source["LocalPort"];
	        this.RTT = source["RTT"];
	        this.RTTNano = source["RTTNano"];
	        this.Location = source["Location"];
	        this.Server = source["Server"];
	        this.Protocol = source["Protocol"];
	        this.Error = source["Error"];
	        this.Entries = this.convertValues(source["Entries"], AddrInfoEnt);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SyslogFilterEnt {
	    Start: string;
	    End: string;
	    Host: string;
	    Tag: string;
	    Message: string;
	    Severity: number;
	
	    static createFrom(source: any = {}) {
	        return new SyslogFilterEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Start = source["Start"];
	        this.End = source["End"];
	        this.Host = source["Host"];
	        this.Tag = source["Tag"];
	        this.Message = source["Message"];
	        this.Severity = source["Severity"];
	    }
	}
	export class SystemInfo {
	    version: string;
	    commit: string;
	    status: string;
	    time: string;
	    uptime: string;
	    num_cpu: number;
	    node_count: number;
	    poll_count: number;
	    ping_mode: string;
	    receivers: Record<string, ReceiverStatusInfo>;
	    has_update: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SystemInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.commit = source["commit"];
	        this.status = source["status"];
	        this.time = source["time"];
	        this.uptime = source["uptime"];
	        this.num_cpu = source["num_cpu"];
	        this.node_count = source["node_count"];
	        this.poll_count = source["poll_count"];
	        this.ping_mode = source["ping_mode"];
	        this.receivers = this.convertValues(source["receivers"], ReceiverStatusInfo, true);
	        this.has_update = source["has_update"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TrapFilterEnt {
	    Start: string;
	    End: string;
	    From: string;
	    Type: string;
	
	    static createFrom(source: any = {}) {
	        return new TrapFilterEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Start = source["Start"];
	        this.End = source["End"];
	        this.From = source["From"];
	        this.Type = source["Type"];
	    }
	}
	export class UpdatePosEnt {
	    ID: string;
	    X: number;
	    Y: number;
	
	    static createFrom(source: any = {}) {
	        return new UpdatePosEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.X = source["X"];
	        this.Y = source["Y"];
	    }
	}
	export class nottifyOAuth2Info {
	    HasAccessToken: boolean;
	    HasRefreshToken: boolean;
	    Expiry: string;
	    RedirectURL: string;
	
	    static createFrom(source: any = {}) {
	        return new nottifyOAuth2Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.HasAccessToken = source["HasAccessToken"];
	        this.HasRefreshToken = source["HasRefreshToken"];
	        this.Expiry = source["Expiry"];
	        this.RedirectURL = source["RedirectURL"];
	    }
	}

}

export namespace model {
	
	export class ModelInfo {
	    name: string;
	    path: string;
	    size: number;
	    size_human: string;
	    // Go type: time
	    mod_time: any;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new ModelInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.size = source["size"];
	        this.size_human = source["size_human"];
	        this.mod_time = this.convertValues(source["mod_time"], null);
	        this.type = source["type"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PresetModelInfo {
	    name: string;
	    url: string;
	    description: string;
	    size: string;
	    params: string;
	
	    static createFrom(source: any = {}) {
	        return new PresetModelInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.url = source["url"];
	        this.description = source["description"];
	        this.size = source["size"];
	        this.params = source["params"];
	    }
	}

}

export namespace pki {
	
	export class CSRReqEnt {
	    KeyType: string;
	    CommonName: string;
	    OrganizationalUnit: string;
	    Organization: string;
	    Locality: string;
	    Province: string;
	    Country: string;
	    Sans: string;
	
	    static createFrom(source: any = {}) {
	        return new CSRReqEnt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.KeyType = source["KeyType"];
	        this.CommonName = source["CommonName"];
	        this.OrganizationalUnit = source["OrganizationalUnit"];
	        this.Organization = source["Organization"];
	        this.Locality = source["Locality"];
	        this.Province = source["Province"];
	        this.Country = source["Country"];
	        this.Sans = source["Sans"];
	    }
	}

}

export namespace sigma {
	
	export class SigmaPackInfo {
	    name: string;
	    rule_count: number;
	    description: string;
	    rules?: string[];
	
	    static createFrom(source: any = {}) {
	        return new SigmaPackInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.rule_count = source["rule_count"];
	        this.description = source["description"];
	        this.rules = source["rules"];
	    }
	}

}

export namespace topology {
	
	export class CollectionDiagnostic {
	    TargetID: string;
	    TargetName: string;
	    TargetIP: string;
	    Protocol: string;
	    Status: string;
	    Message: string;
	    DurationMs: number;
	
	    static createFrom(source: any = {}) {
	        return new CollectionDiagnostic(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.TargetID = source["TargetID"];
	        this.TargetName = source["TargetName"];
	        this.TargetIP = source["TargetIP"];
	        this.Protocol = source["Protocol"];
	        this.Status = source["Status"];
	        this.Message = source["Message"];
	        this.DurationMs = source["DurationMs"];
	    }
	}
	export class DuplicateNodeProposal {
	    PrimaryEntityID: string;
	    DuplicateIDs: string[];
	    MatchReason: string;
	
	    static createFrom(source: any = {}) {
	        return new DuplicateNodeProposal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.PrimaryEntityID = source["PrimaryEntityID"];
	        this.DuplicateIDs = source["DuplicateIDs"];
	        this.MatchReason = source["MatchReason"];
	    }
	}
	export class VirtualSwitchProposal {
	    SuggestedID: string;
	    Name: string;
	    UplinkEntityID: string;
	    UplinkPortID: string;
	    UplinkPortName: string;
	    DownstreamNodeIDs: string[];
	    MACCount: number;
	    Confidence: number;
	
	    static createFrom(source: any = {}) {
	        return new VirtualSwitchProposal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.SuggestedID = source["SuggestedID"];
	        this.Name = source["Name"];
	        this.UplinkEntityID = source["UplinkEntityID"];
	        this.UplinkPortID = source["UplinkPortID"];
	        this.UplinkPortName = source["UplinkPortName"];
	        this.DownstreamNodeIDs = source["DownstreamNodeIDs"];
	        this.MACCount = source["MACCount"];
	        this.Confidence = source["Confidence"];
	    }
	}

}

