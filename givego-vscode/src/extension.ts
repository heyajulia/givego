import * as vscode from 'vscode';
import {
    LanguageClient,
    LanguageClientOptions,
    ServerOptions,
} from 'vscode-languageclient/node';

let client: LanguageClient | undefined;

export function activate(context: vscode.ExtensionContext) {
    const config = vscode.workspace.getConfiguration('givego');
    const lspEnabled = config.get<boolean>('lsp.enabled', true);

    if (!lspEnabled) {
        console.log('Givego LSP is disabled');
        return;
    }

    const command = config.get<string>('lsp.path', 'givego');

    const serverOptions: ServerOptions = {
        command: command,
        args: ['lsp'],
    };

    const clientOptions: LanguageClientOptions = {
        documentSelector: [{ scheme: 'file', language: 'givego' }],
        synchronize: {
            fileEvents: vscode.workspace.createFileSystemWatcher('**/*.givego'),
        },
        outputChannelName: 'Givego Language Server',
    };

    client = new LanguageClient(
        'givego',
        'Givego Language Server',
        serverOptions,
        clientOptions
    );

    // Start the client, which also starts the server
    client.start();

    console.log('Givego language server started');
}

export function deactivate(): Thenable<void> | undefined {
    if (!client) {
        return undefined;
    }
    return client.stop();
}
