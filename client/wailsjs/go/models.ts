export namespace update {
	
	export class Status {
	    state: string;
	    sha: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.sha = source["sha"];
	    }
	}

}

