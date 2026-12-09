export namespace main {
	
	export class FormulaRequest {
	    op: string;
	    a: string;
	    b: string;
	
	    static createFrom(source: any = {}) {
	        return new FormulaRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.op = source["op"];
	        this.a = source["a"];
	        this.b = source["b"];
	    }
	}
	export class GenerateRequest {
	    kind: string;
	    min: string;
	    max: string;
	    count: number;
	    text: string;
	    init: string;
	    step: string;
	    value: string;
	    rows: number;
	    cols: number;
	    square: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GenerateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.min = source["min"];
	        this.max = source["max"];
	        this.count = source["count"];
	        this.text = source["text"];
	        this.init = source["init"];
	        this.step = source["step"];
	        this.value = source["value"];
	        this.rows = source["rows"];
	        this.cols = source["cols"];
	        this.square = source["square"];
	    }
	}
	export class SampleRequest {
	    text: string;
	    size: number;
	    repeat: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SampleRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.size = source["size"];
	        this.repeat = source["repeat"];
	    }
	}
	export class SolsticeRequest {
	    source: string;
	    docs: string[];
	    active: number;
	    output: string;
	    ans: string;
	
	    static createFrom(source: any = {}) {
	        return new SolsticeRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.docs = source["docs"];
	        this.active = source["active"];
	        this.output = source["output"];
	        this.ans = source["ans"];
	    }
	}
	export class SolsticeResultPayload {
	    steps: model.SolsticeStep[];
	    docs: string[];
	    output: string;
	    ans: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new SolsticeResultPayload(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steps = this.convertValues(source["steps"], model.SolsticeStep);
	        this.docs = source["docs"];
	        this.output = source["output"];
	        this.ans = source["ans"];
	        this.error = source["error"];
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
	export class TransformRequest {
	    op: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new TransformRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.op = source["op"];
	        this.text = source["text"];
	    }
	}

}

export namespace model {
	
	export class FileEntry {
	    name: string;
	    ext: string;
	    path: string;
	    size: number;
	    created: string;
	    modified: string;
	
	    static createFrom(source: any = {}) {
	        return new FileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.ext = source["ext"];
	        this.path = source["path"];
	        this.size = source["size"];
	        this.created = source["created"];
	        this.modified = source["modified"];
	    }
	}
	export class Settings {
	    theme: string;
	    folderPath: string;
	    fontFamily: string;
	    fontSize: number;
	    textColor: string;
	    backgroundColor: string;
	    wordWrap: boolean;
	    decimalPlaces: number;
	    generateSeparator: string;
	    matrixWithBrackets: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.folderPath = source["folderPath"];
	        this.fontFamily = source["fontFamily"];
	        this.fontSize = source["fontSize"];
	        this.textColor = source["textColor"];
	        this.backgroundColor = source["backgroundColor"];
	        this.wordWrap = source["wordWrap"];
	        this.decimalPlaces = source["decimalPlaces"];
	        this.generateSeparator = source["generateSeparator"];
	        this.matrixWithBrackets = source["matrixWithBrackets"];
	    }
	}
	export class Bootstrap {
	    version: string;
	    settings: Settings;
	    fonts: string[];
	    files: FileEntry[];
	    folders: string[];
	    order: Record<string, Array<string>>;
	    warning: string;
	    folderReady: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Bootstrap(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.settings = this.convertValues(source["settings"], Settings);
	        this.fonts = source["fonts"];
	        this.files = this.convertValues(source["files"], FileEntry);
	        this.folders = source["folders"];
	        this.order = source["order"];
	        this.warning = source["warning"];
	        this.folderReady = source["folderReady"];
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
	export class ComputeResult {
	    ok: boolean;
	    label: string;
	    kind: string;
	    text: string;
	    values: string[];
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new ComputeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.label = source["label"];
	        this.kind = source["kind"];
	        this.text = source["text"];
	        this.values = source["values"];
	        this.detail = source["detail"];
	    }
	}
	export class Document {
	    name: string;
	    ext: string;
	    path: string;
	    content: string;
	    encoding: string;
	    size: number;
	    created: string;
	    modified: string;
	
	    static createFrom(source: any = {}) {
	        return new Document(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.ext = source["ext"];
	        this.path = source["path"];
	        this.content = source["content"];
	        this.encoding = source["encoding"];
	        this.size = source["size"];
	        this.created = source["created"];
	        this.modified = source["modified"];
	    }
	}
	
	export class LedgerGroup {
	    name: string;
	    members: string[];
	
	    static createFrom(source: any = {}) {
	        return new LedgerGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.members = source["members"];
	    }
	}
	export class LedgerData {
	    groups: LedgerGroup[];
	    years: number[];
	    entries: number;
	
	    static createFrom(source: any = {}) {
	        return new LedgerData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groups = this.convertValues(source["groups"], LedgerGroup);
	        this.years = source["years"];
	        this.entries = source["entries"];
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
	
	export class LedgerLine {
	    name: string;
	    price: string;
	    count: number;
	    shares: number[];
	
	    static createFrom(source: any = {}) {
	        return new LedgerLine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.price = source["price"];
	        this.count = source["count"];
	        this.shares = source["shares"];
	    }
	}
	export class LedgerOrder {
	    id: string;
	    group: string;
	    payer: number;
	    lines: LedgerLine[];
	
	    static createFrom(source: any = {}) {
	        return new LedgerOrder(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.group = source["group"];
	        this.payer = source["payer"];
	        this.lines = this.convertValues(source["lines"], LedgerLine);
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
	export class LedgerRow {
	    member: string;
	    amount: string;
	    payer: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LedgerRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.member = source["member"];
	        this.amount = source["amount"];
	        this.payer = source["payer"];
	    }
	}
	export class LedgerOrderLine {
	    name: string;
	    price: string;
	    count: number;
	    shares: string[];
	
	    static createFrom(source: any = {}) {
	        return new LedgerOrderLine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.price = source["price"];
	        this.count = source["count"];
	        this.shares = source["shares"];
	    }
	}
	export class LedgerOrderDetail {
	    id: string;
	    date: string;
	    group: string;
	    payer: string;
	    total: string;
	    lines: LedgerOrderLine[];
	    rows: LedgerRow[];
	    legacy: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LedgerOrderDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.date = source["date"];
	        this.group = source["group"];
	        this.payer = source["payer"];
	        this.total = source["total"];
	        this.lines = this.convertValues(source["lines"], LedgerOrderLine);
	        this.rows = this.convertValues(source["rows"], LedgerRow);
	        this.legacy = source["legacy"];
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
	
	export class LedgerRecord {
	    date: string;
	    member: string;
	    amount: string;
	    order: string;
	
	    static createFrom(source: any = {}) {
	        return new LedgerRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.member = source["member"];
	        this.amount = source["amount"];
	        this.order = source["order"];
	    }
	}
	
	export class LedgerSettlement {
	    group: string;
	    payer: string;
	    total: string;
	    rows: LedgerRow[];
	    text: string;
	    saved: number;
	
	    static createFrom(source: any = {}) {
	        return new LedgerSettlement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.group = source["group"];
	        this.payer = source["payer"];
	        this.total = source["total"];
	        this.rows = this.convertValues(source["rows"], LedgerRow);
	        this.text = source["text"];
	        this.saved = source["saved"];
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
	export class LedgerSlice {
	    member: string;
	    amount: string;
	
	    static createFrom(source: any = {}) {
	        return new LedgerSlice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.member = source["member"];
	        this.amount = source["amount"];
	    }
	}
	export class LedgerYear {
	    year: number;
	    amount: string;
	
	    static createFrom(source: any = {}) {
	        return new LedgerYear(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.amount = source["amount"];
	    }
	}
	export class LedgerStats {
	    members: string[];
	    groups: string[];
	    years: number[];
	    member: string;
	    group: string;
	    year: number;
	    month: number;
	    months: string[];
	    days: string[];
	    yearly: LedgerYear[];
	    records: LedgerRecord[];
	    slices: LedgerSlice[];
	    sliceTotal: string;
	    total: string;
	    empty: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LedgerStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.members = source["members"];
	        this.groups = source["groups"];
	        this.years = source["years"];
	        this.member = source["member"];
	        this.group = source["group"];
	        this.year = source["year"];
	        this.month = source["month"];
	        this.months = source["months"];
	        this.days = source["days"];
	        this.yearly = this.convertValues(source["yearly"], LedgerYear);
	        this.records = this.convertValues(source["records"], LedgerRecord);
	        this.slices = this.convertValues(source["slices"], LedgerSlice);
	        this.sliceTotal = source["sliceTotal"];
	        this.total = source["total"];
	        this.empty = source["empty"];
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
	
	
	export class SolsticeStep {
	    command: string;
	    ok: boolean;
	    error: string;
	    label: string;
	    target: string;
	    kind: string;
	    text: string;
	    ans: string;
	
	    static createFrom(source: any = {}) {
	        return new SolsticeStep(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.command = source["command"];
	        this.ok = source["ok"];
	        this.error = source["error"];
	        this.label = source["label"];
	        this.target = source["target"];
	        this.kind = source["kind"];
	        this.text = source["text"];
	        this.ans = source["ans"];
	    }
	}
	export class TextStats {
	    chars: number;
	    lines: number;
	    items: number;
	    numeric: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TextStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chars = source["chars"];
	        this.lines = source["lines"];
	        this.items = source["items"];
	        this.numeric = source["numeric"];
	    }
	}

}

