import { ClickerProcess } from "./clicker";
import { BiDiClient } from "./bidi";
import { TimeoutError } from "./utils/errors";

export interface MobileLaunchOptions {
    /** URL of the Appium server (e.g. http://localhost:4723) */
    url?: string;
    /** Appium Capabilities */
    capabilities?: Record<string, any>;
    /** Port to run the Clicker proxy on (0 for random) */
    proxyPort?: number;
    /** Path to clicker binary (optional) */
    executablePath?: string;
}

export class MobileSession {
    private client: BiDiClient;
    private process: ClickerProcess;
    private sessionId: string;

    constructor(client: BiDiClient, process: ClickerProcess, sessionId: string) {
        this.client = client;
        this.process = process;
        this.sessionId = sessionId;
    }

    async tap(selector: string, strategy?: string): Promise<void> {
        await this.client.send("vibium:mobile:tap", { selector, strategy });
    }

    async type(selector: string, text: string, strategy?: string): Promise<void> {
        await this.client.send("vibium:mobile:type", { selector, text, strategy });
    }

    async waitFor(selector: string, timeoutMs: number = 10000, strategy?: string): Promise<void> {
        try {
            await this.client.send("vibium:mobile:waitFor", { selector, timeout: timeoutMs, strategy });
        } catch (e: any) {
            throw new TimeoutError("element", timeoutMs, `waiting for '${selector}'`);
        }
    }

    async source(): Promise<string> {
        const result = await this.client.send<{ source: string }>("vibium:mobile:source");
        return result.source;
    }

    async handlePermissionDialog(): Promise<void> {
        // Generic handler for 'Allow While Using App'
        await this.waitFor("Allow While Using App", 5000);
        await this.tap("Allow While Using App");
    }

    async setGeoLocation(location: { latitude: number; longitude: number; altitude?: number }): Promise<void> {
        await this.client.send("vibium:mobile:location", location);
    }

    async tapCoordinates(x: number, y: number): Promise<void> {
        const actions = {
            actions: [{
                type: "pointer",
                id: "finger1",
                parameters: { pointerType: "touch" },
                actions: [
                    { type: "pointerMove", duration: 0, x, y },
                    { type: "pointerDown", button: 0 },
                    { type: "pause", duration: 200 },
                    { type: "pointerUp", button: 0 }
                ]
            }]
        };
        await this.client.send("vibium:mobile:actions", actions);
    }

    async quit(): Promise<void> {
        await this.client.send("vibium:mobile:quit");
        await this.client.close();
        await this.process.stop();
    }
}

export const mobile = {
    connect: async (options: MobileLaunchOptions): Promise<MobileSession> => {
        const url = options.url || "http://localhost:4723";
        const capabilities = options.capabilities || {};

        // 1. Start Clicker Proxy
        const process = await ClickerProcess.start({
            port: options.proxyPort,
            executablePath: options.executablePath
        });

        // 2. Connect to Clicker via WebSocket (append /mobile path)
        const wsUrl = `ws://localhost:${process.port}/mobile`;
        const client = await BiDiClient.connect(wsUrl);

        // 3. Initialize Appium Session via Proxy
        try {
            const result = await client.send<{ sessionId: string }>("vibium:mobile:connect", {
                url,
                capabilities
            });
            return new MobileSession(client, process, result.sessionId);
        } catch (err) {
            process.stop();
            throw err;
        }
    }
};
