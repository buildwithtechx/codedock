import { Check, Download, RefreshCw, Server } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import { Badge } from '@codedock/ui/badge';
import { Button } from '@codedock/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@codedock/ui/dialog';
import { Input } from '@codedock/ui/input';
import { Label } from '@codedock/ui/label';
import { Textarea } from '@codedock/ui/textarea';
import { useAdoptTakeover, useScanTakeover } from '#/hooks/use-servers';
import type { TakeoverDiscoveredContainer } from '#/services/servers';

export function ServerTakeoverDialog() {
  const [open, setOpen] = useState(false);
  const [step, setStep] = useState<'credentials' | 'discovered'>('credentials');
  const [host, setHost] = useState('');
  const [port, setPort] = useState('22');
  const [sshUser, setSshUser] = useState('root');
  const [sshKey, setSshKey] = useState('');
  const [sshFingerprint, setSshFingerprint] = useState('');
  const [runId, setRunId] = useState('');
  const [detectedPlatform, setDetectedPlatform] = useState('docker');
  const [containers, setContainers] = useState<TakeoverDiscoveredContainer[]>([]);
  const [selectedNames, setSelectedNames] = useState<string[]>([]);
  const [targetProject, setTargetProject] = useState('takeover-project');

  const scanMutation = useScanTakeover();
  const adoptMutation = useAdoptTakeover();

  const handleScan = () => {
    const parsedPort = Number.parseInt(port, 10);
    if (Number.isNaN(parsedPort) || parsedPort < 1 || parsedPort > 65535) {
      toast.error('Invalid SSH port. Must be between 1 and 65535');
      return;
    }
    scanMutation.mutate(
      {
        host: host.trim(),
        port: parsedPort,
        sshUser: sshUser.trim(),
        sshKey,
        sshFingerprint: sshFingerprint.trim(),
      },
      {
        onSuccess: (data) => {
          const discovered = data.stack?.containers ?? [];
          setRunId(data.runId);
          setDetectedPlatform(data.stack?.platform || 'docker');
          setContainers(discovered);
          setSelectedNames(discovered.map((c) => c.name));
          setStep('discovered');
          toast.success(`Discovered ${discovered.length} containers`);
        },
        onError: (err: Error) => {
          toast.error(err.message || 'SSH scan failed');
        },
      }
    );
  };

  const handleAdopt = () => {
    adoptMutation.mutate(
      { runId, projectName: targetProject.trim(), serviceNames: selectedNames },
      {
        onSuccess: () => {
          toast.success('Successfully adopted server stacks!');
          setOpen(false);
          setSshKey('');
          setStep('credentials');
        },
        onError: (err: Error) => {
          toast.error(err.message || 'Failed to adopt stacks');
        },
      }
    );
  };

  const toggleSelect = (name: string) => {
    setSelectedNames((prev) =>
      prev.includes(name) ? prev.filter((item) => item !== name) : [...prev, name]
    );
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(isOpen) => {
        setOpen(isOpen);
        if (!isOpen) {
          setSshKey('');
        }
      }}
    >
      <DialogTrigger asChild>
        <Button variant="outline" className="gap-2 border-border/50">
          <Download className="h-4 w-4 text-blue-400" />
          Takeover Server Wizard
        </Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-150">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Server className="h-5 w-5 text-primary" />
            Server Takeover & Migration Wizard
          </DialogTitle>
          <DialogDescription>
            Import running containers from Dokploy, Coolify, Dokku, or plain Docker via SSH.
          </DialogDescription>
        </DialogHeader>

        {step === 'credentials' ? (
          <div className="grid gap-4 py-4">
            <div className="grid grid-cols-3 gap-4">
              <div className="col-span-2 grid gap-2">
                <Label>Host / IP Address</Label>
                <Input
                  value={host}
                  onChange={(e) => setHost(e.target.value)}
                  placeholder="192.168.1.100"
                />
              </div>
              <div className="grid gap-2">
                <Label>SSH Port</Label>
                <Input value={port} onChange={(e) => setPort(e.target.value)} />
              </div>
            </div>
            <div className="grid gap-2">
              <Label>SSH User</Label>
              <Input value={sshUser} onChange={(e) => setSshUser(e.target.value)} />
            </div>
            <div className="grid gap-2">
              <Label>SSH Private Key</Label>
              <Textarea
                value={sshKey}
                onChange={(e) => setSshKey(e.target.value)}
                placeholder="-----BEGIN OPENSSH PRIVATE KEY-----"
                rows={5}
              />
            </div>
            <div className="grid gap-2">
              <Label>SSH Host Key Fingerprint</Label>
              <Input
                value={sshFingerprint}
                onChange={(e) => setSshFingerprint(e.target.value)}
                placeholder="SHA256:..."
              />
            </div>
            <Button
              onClick={handleScan}
              disabled={
                !host.trim() ||
                !sshUser.trim() ||
                !sshKey.trim() ||
                !sshFingerprint.trim() ||
                scanMutation.isPending
              }
              className="gap-2"
            >
              {scanMutation.isPending ? (
                <RefreshCw className="h-4 w-4 animate-spin" />
              ) : (
                <Download className="h-4 w-4" />
              )}
              {scanMutation.isPending ? 'Scanning Server...' : 'Scan Server Stacks'}
            </Button>
          </div>
        ) : (
          <div className="grid gap-4 py-4">
            <div className="grid gap-2">
              <Label>Target Codedock Project Name</Label>
              <Input value={targetProject} onChange={(e) => setTargetProject(e.target.value)} />
            </div>
            <div className="max-h-75 space-y-2 overflow-y-auto">
              <Label>Discovered Containers ({containers.length})</Label>
              {containers.map((c) => (
                <button
                  type="button"
                  key={c.name}
                  onClick={() => toggleSelect(c.name)}
                  className={`flex w-full cursor-pointer items-center justify-between rounded-lg border p-3 text-left transition-colors ${
                    selectedNames.includes(c.name)
                      ? 'border-primary bg-primary/5'
                      : 'border-border/50'
                  }`}
                >
                  <div>
                    <div className="flex items-center gap-2">
                      <span className="font-medium text-sm">{c.name}</span>
                      <Badge variant="outline" className="text-[10px] capitalize">
                        {detectedPlatform}
                      </Badge>
                    </div>
                    <p className="font-mono text-muted-foreground text-xs">{c.image}</p>
                  </div>
                  {selectedNames.includes(c.name) && <Check className="h-4 w-4 text-primary" />}
                </button>
              ))}
            </div>
            <div className="flex gap-2">
              <Button variant="outline" onClick={() => setStep('credentials')}>
                Back
              </Button>
              <Button
                onClick={handleAdopt}
                disabled={
                  selectedNames.length === 0 || !targetProject.trim() || adoptMutation.isPending
                }
                className="flex-1"
              >
                {adoptMutation.isPending
                  ? 'Adopting Stacks...'
                  : `Adopt ${selectedNames.length} Stacks into Codedock`}
              </Button>
            </div>
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}
