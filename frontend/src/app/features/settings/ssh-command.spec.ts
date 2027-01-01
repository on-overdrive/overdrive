import { nameOfHost, parseSSHCommand } from './ssh-command';

describe('parseSSHCommand', () => {
  it.each([
    [
      'ssh deploy@api.example.com',
      { host: 'api.example.com', user: 'deploy', port: 0, identityFile: '' },
    ],
    [
      'ssh -p 2222 -i ~/.ssh/deploy deploy@api.example.com',
      { host: 'api.example.com', user: 'deploy', port: 2222, identityFile: '~/.ssh/deploy' },
    ],
    [
      'ssh -vp2222 -l ops -o IdentityFile="/Users/ada/my keys/id" prod',
      { host: 'prod', user: 'ops', port: 2222, identityFile: '/Users/ada/my keys/id' },
    ],
    [
      'ssh -o Port=2200 -o User=root -A 10.0.0.4 uptime',
      { host: '10.0.0.4', user: 'root', port: 2200, identityFile: '' },
    ],
    [
      'ssh ssh://ada@[fe80::1]:2022',
      { host: 'fe80::1', user: 'ada', port: 2022, identityFile: '' },
    ],
    [
      'ssh pi@10.0.0.4 -p 2222 -i ~/.ssh/pi',
      { host: '10.0.0.4', user: 'pi', port: 2222, identityFile: '~/.ssh/pi' },
    ],
    [
      'ssh pi@10.0.0.4 -v mkdir -p 2222',
      { host: '10.0.0.4', user: 'pi', port: 0, identityFile: '' },
    ],
    ['/usr/bin/ssh -J bastion -- web-1', { host: 'web-1', user: '', port: 0, identityFile: '' }],
  ])('reads %s', (command, expected) => {
    expect(parseSSHCommand(command)).toEqual(expected);
  });

  it('refuses what is not an ssh command', () => {
    expect(parseSSHCommand('api.example.com')).toBeUndefined();
    expect(parseSSHCommand('scp file host:')).toBeUndefined();
    expect(parseSSHCommand('ssh -p 22')).toBeUndefined();
  });
});

describe('nameOfHost', () => {
  it('names a connection after the first label of its host', () => {
    expect(nameOfHost('api.example.com')).toBe('api');
    expect(nameOfHost('10.0.0.4')).toBe('10.0.0.4');
    expect(nameOfHost('prod')).toBe('prod');
  });
});
