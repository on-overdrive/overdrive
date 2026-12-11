import type { Message, ToolCall } from '@backend/features/conversations';
import { runningTool, toolActivity } from './tool-activity';

function tool(fields: Partial<ToolCall>): ToolCall {
  return {
    id: '1',
    name: 'Bash',
    summary: '',
    input: '',
    diff: '',
    output: '',
    done: false,
    ...fields,
  } as ToolCall;
}

describe('toolActivity', () => {
  it('reads the words the agent gave the tool', () => {
    expect(toolActivity(tool({ input: '{"command":"ls","description":"List the files"}' }))).toBe(
      'List the files',
    );
    expect(
      toolActivity(
        tool({ name: 'mcp__overdrive__ssh_run', input: '{"reason":"Check the containers"}' }),
      ),
    ).toBe('Check the containers');
  });

  it('falls back on the name and the gist, without the server of an MCP tool', () => {
    expect(toolActivity(tool({ name: 'mcp__overdrive__ssh_run', summary: 'uptime' }))).toBe(
      'ssh_run: uptime',
    );
  });
});

describe('runningTool', () => {
  it('finds the unfinished tool at the end of the conversation', () => {
    const running = tool({ id: '2' });
    const messages = [
      {
        role: 'assistant',
        parts: [
          { kind: 'tool', tool: tool({ done: true }) },
          { kind: 'tool', tool: running },
        ],
      },
    ] as unknown as Message[];
    expect(runningTool(messages)).toBe(running);
    expect(runningTool([...messages, { role: 'user', parts: [] } as unknown as Message])).toBe(
      undefined,
    );
  });
});
