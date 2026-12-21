import { Component, computed, effect, inject, input, output, signal } from '@angular/core';
import {
  McpServersStore,
  type McpServer,
  type McpServerDraft,
} from '@core/workspace/mcp-servers-store';
import { ToastStore } from '@core/notifications/toast-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import {
  formatKeyValues,
  isComplete,
  nameProblem,
  joinCommandLine,
  parseKeyValues,
  splitCommandLine,
} from '../server-text';

const TRANSPORTS: SegmentOption<'stdio' | 'http'>[] = [
  { value: 'stdio', label: 'Local command', icon: 'terminal' },
  { value: 'http', label: 'HTTP address', icon: 'globe' },
];

/** Adds an MCP server or changes one: a local command, or an HTTP address. */
@Component({
  selector: 'app-mcp-server-form',
  imports: [TranslatePipe, SegmentedControl],
  templateUrl: './mcp-server-form.html',
  styleUrl: './mcp-server-form.css',
})
export class McpServerForm {
  /** The server to change; none to add one. */
  readonly server = input<McpServer | undefined>(undefined);
  /** The connection a new server starts with. */
  readonly startTransport = input<'stdio' | 'http'>('stdio');
  readonly saved = output<McpServer>();
  readonly cancelled = output<void>();

  private readonly store = inject(McpServersStore);
  private readonly toasts = inject(ToastStore);
  protected readonly transports = TRANSPORTS;
  protected readonly name = signal('');
  protected readonly transport = signal<'stdio' | 'http'>('stdio');
  protected readonly commandLine = signal('');
  protected readonly environment = signal('');
  protected readonly url = signal('');
  protected readonly headers = signal('');
  protected readonly saving = signal(false);

  private readonly draft = computed<McpServerDraft>(() => {
    const [command = '', ...args] = splitCommandLine(this.commandLine());
    return {
      id: this.server()?.id,
      name: this.name().trim(),
      transport: this.transport(),
      command,
      arguments: args,
      environment: parseKeyValues(this.environment(), '='),
      url: this.url().trim(),
      headers: parseKeyValues(this.headers(), ':'),
    };
  });
  protected readonly problem = computed(() => nameProblem(this.name()));
  protected readonly problemMessages = {
    invalid: 'A name holds letters, digits, - and _ only',
    reserved: 'This name is the one of the tools of Overdrive',
  };
  protected readonly complete = computed(() => isComplete(this.draft()));

  constructor() {
    // Another server, or a new one, starts from its own values.
    effect(() => {
      const server = this.server();
      this.name.set(server?.name ?? '');
      this.transport.set(server?.transport ?? this.startTransport());
      this.commandLine.set(server ? joinCommandLine(server.command, server.arguments) : '');
      this.environment.set(formatKeyValues(server?.environment ?? {}, '='));
      this.url.set(server?.url ?? '');
      this.headers.set(formatKeyValues(server?.headers ?? {}, ':'));
    });
  }

  protected async save(): Promise<void> {
    this.saving.set(true);
    try {
      this.saved.emit(await this.store.save(this.draft()));
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.saving.set(false);
    }
  }
}
