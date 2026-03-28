export namespace models {

	export class Alert {
	    id: number;
	    alert_type: string;
	    message: string;
	    is_read: boolean;
	    // Go type: time
	    created_at: any;

	    static createFrom(source: any = {}) {
	        return new Alert(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.alert_type = source["alert_type"];
	        this.message = source["message"];
	        this.is_read = source["is_read"];
	        this.created_at = this.convertValues(source["created_at"], null);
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
	export class FileAccessLog {
	    id: number;
	    file_path: string;
	    process_id: number;
	    // Go type: time
	    created_at: any;

	    static createFrom(source: any = {}) {
	        return new FileAccessLog(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.file_path = source["file_path"];
	        this.process_id = source["process_id"];
	        this.created_at = this.convertValues(source["created_at"], null);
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
	export class SystemStatLog {
	    id: number;
	    cpu_usage: number;
	    ram_usage: number;
	    disk_usage: number;
	    // Go type: time
	    created_at: any;

	    static createFrom(source: any = {}) {
	        return new SystemStatLog(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.cpu_usage = source["cpu_usage"];
	        this.ram_usage = source["ram_usage"];
	        this.disk_usage = source["disk_usage"];
	        this.created_at = this.convertValues(source["created_at"], null);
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

}
