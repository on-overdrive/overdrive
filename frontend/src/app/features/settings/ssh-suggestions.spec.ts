import { destinationOf, suggestConnections } from './ssh-suggestions';

const destinations = (commands: string[], saved: Parameters<typeof suggestConnections>[1] = []) =>
  suggestConnections(commands, saved).map(destinationOf);

describe('suggestConnections', () => {
  it('lists each destination once, the most used first, then the latest', () => {
    expect(
      destinations([
        'ssh late',
        'ssh ops@api -p 2200',
        'ssh -p 2222 ops@api',
        'ssh early',
        'ssh early ls',
      ]),
    ).toEqual(['early', 'late', 'ops@api:2200', 'ops@api:2222']);
  });

  it('leaves out the saved connections, git hosts and what is no host', () => {
    expect(
      destinations(
        [
          'ssh ops@api',
          'ssh -T git@github.com',
          'ssh $HOST',
          'ssh "$USER"@web',
          'ssh web; exit',
          'ssh -V',
          'ssh db',
        ],
        [{ host: 'api', user: 'ops', port: 0 }],
      ),
    ).toEqual(['db']);
  });

  it('takes the key file from any command to the same destination', () => {
    expect(suggestConnections(['ssh api', 'ssh -i ~/.ssh/api api'], [])[0].identityFile).toBe(
      '~/.ssh/api',
    );
  });
});
