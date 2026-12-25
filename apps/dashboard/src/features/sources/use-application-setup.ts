import { useRef, useState } from 'react';
import type { CreateAppServiceRequest } from '#/interfaces/services';
import type { RuntimeReview, RuntimeTarget } from '#/features/services/runtime-types';
import {
  useApplyRuntime,
  useCreateApp,
  useCreateVariable,
  useReviewRuntime,
} from '#/hooks/use-apps';
import { useListCanvasSummaries } from '#/hooks/use-canvas';
import { useRuntimeClusters } from '#/hooks/use-clusters';
import { useTrigger } from '#/hooks/use-deployments';
import { useListByProject } from '#/hooks/use-environments';
import { useGetProject, useInspectRepository } from '#/hooks/use-projects';
import { useListRegistries } from '#/hooks/use-registries';
import {
  type ApplicationSetupProps,
  parseSetupVariables,
  type RepositoryInspection,
  setupDefaults,
} from './application-setup-types';
import {
  describeDestination,
  emptyDestination,
  type SetupDestination,
  toRuntimeTarget,
} from './destination-picker';

export function useApplicationSetup(props: ApplicationSetupProps) {
  const [projectId, setProjectId] = useState(props.projectId);
  const [selectedEnvironment, setEnvironment] = useState('');
  const [source, setSource] = useState(props.initialSource ?? 'git');
  const [draft, setDraft] = useState<CreateAppServiceRequest>({
    ...setupDefaults,
    projectId,
    ...(props.initialName ? { name: props.initialName } : {}),
    ...(props.initialRepositoryUrl ? { repositoryUrl: props.initialRepositoryUrl } : {}),
    ...(props.initialBranch ? { branch: props.initialBranch } : {}),
    ...(props.initialRootDirectory ? { rootDirectory: props.initialRootDirectory } : {}),
  });
  const [variables, setVariables] = useState('');
  const [review, setReview] = useState(false);
  const [error, setError] = useState('');
  const [detection, setDetection] = useState<RepositoryInspection>();
  const [deploymentId, setDeploymentId] = useState('');
  const [destination, setDestination] = useState<SetupDestination>(emptyDestination);
  const created = useRef('');
  const creationId = useRef(crypto.randomUUID());
  const savedVariables = useRef(new Set<string>());
  const requestSequence = useRef(0);
  const environments = useListByProject(projectId);
  const environmentId =
    environments.data?.data?.find((env) => env.id === selectedEnvironment)?.id ??
    environments.data?.data?.find((env) => env.isDefault)?.id ??
    environments.data?.data?.[0]?.id ??
    '';
  const projects = useListCanvasSummaries(props.isOpen);
  const project = useGetProject(projectId, props.isOpen);
  const serverId = project.data?.data.serverId ?? '';
  const clusters = useRuntimeClusters(projectId, props.isOpen && destination.kind === 'kubernetes');
  const registries = useListRegistries(
    projectId,
    props.isOpen && destination.kind === 'kubernetes'
  );
  const inspectMutation = useInspectRepository<RepositoryInspection>(projectId);
  const createAppMutation = useCreateApp();
  const reviewRuntimeMutation = useReviewRuntime<RuntimeReview>();
  const applyRuntimeMutation = useApplyRuntime();
  const createVarMutation = useCreateVariable();
  const triggerMutation = useTrigger();
  const [applyPending, setApplyPending] = useState(false);
  const [applyError, setApplyError] = useState<Error | null>(null);
  const [applySuccess, setApplySuccess] = useState(false);
  const payload = {
    ...draft,
    id: creationId.current,
    projectId,
    environmentId,
    repositoryUrl: source === 'git' ? draft.repositoryUrl : '',
    imageRef: source === 'image' ? draft.imageRef : '',
  };
  const update = <K extends keyof CreateAppServiceRequest>(
    key: K,
    value: CreateAppServiceRequest[K]
  ) => {
    requestSequence.current++;
    setDraft((previous) => ({ ...previous, [key]: value }));
    setReview(false);
    setError('');
  };
  const inspectAsync = async () => {
    const sequence = ++requestSequence.current;
    try {
      const result = await inspectMutation.mutateAsync({
        repositoryUrl: draft.repositoryUrl,
        branch: draft.branch,
        rootDirectory: draft.rootDirectory,
      });
      if (sequence !== requestSequence.current) return;
      setDetection(result.data);
      const {
        framework: _framework,
        packageManager: _manager,
        warnings: _warnings,
        ...defaults
      } = result.data;
      setDraft((previous) => ({ ...previous, ...defaults }));
      setReview(false);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to inspect repository');
      throw err;
    }
  };
  const inspect = {
    ...inspectMutation,
    mutateAsync: inspectAsync,
    mutate: () => {
      void inspectAsync().catch(() => {});
    },
  };
  const validate = () => {
    if (!environmentId) throw new Error('Select an available environment.');
    if (!draft.name.trim()) throw new Error('Enter an application name.');
    if (source === 'git' && !draft.repositoryUrl.trim()) throw new Error('Enter a repository URL.');
    if (source === 'image' && !draft.imageRef?.trim()) throw new Error('Enter an image reference.');
    if (
      !Number.isInteger(draft.internalPort) ||
      draft.internalPort < 1 ||
      draft.internalPort > 65535
    )
      throw new Error('Port must be between 1 and 65535.');
    if (
      !Number.isFinite(draft.cpuLimit ?? 0) ||
      (draft.cpuLimit ?? 0) < 0 ||
      !Number.isInteger(draft.memoryLimit ?? 0) ||
      (draft.memoryLimit ?? 0) < 0
    )
      throw new Error('CPU and memory limits must be non-negative numbers.');
    if (project.isError || !project.data)
      throw new Error('Deployment target could not be verified.');
    if (destination.kind === 'kubernetes' && !destination.clusterId)
      throw new Error('Select a ready cluster for the Kubernetes destination.');
    if (destination.kind === 'bare') {
      if (!destination.bareNode.serverId.trim()) throw new Error('Select a native server.');
      if (destination.bareRepoUrl.trim()) {
        if (
          !/^https:\/\//.test(destination.bareRepoUrl.trim()) &&
          !/^ssh:\/\//.test(destination.bareRepoUrl.trim()) &&
          !destination.bareRepoUrl.includes('@')
        )
          throw new Error('Native repository must use https, ssh or scp-like syntax.');
      } else {
        if (!destination.bareReleaseUrl.startsWith('https://'))
          throw new Error('Native artifact URL must use https.');
        if (!/^[0-9a-f]{64}$/i.test(destination.bareSha256.trim()))
          throw new Error('Native artifact SHA256 must be 64 hex characters.');
      }
    }
    parseSetupVariables(variables);
  };
  const applyAsync = async (deploy: boolean) => {
    setApplyPending(true);
    setApplyError(null);
    setApplySuccess(false);
    try {
      validate();
      if (!created.current) {
        const app = await createAppMutation.mutateAsync({ environmentId, payload });
        created.current = app.data.id;
      }
      const target: RuntimeTarget = toRuntimeTarget(destination);
      if (target.kind !== 'docker') {
        const runtimeReview = await reviewRuntimeMutation.mutateAsync({
          serviceId: created.current,
          target,
          revision: 0,
        });
        await applyRuntimeMutation.mutateAsync({
          serviceId: created.current,
          operationId: runtimeReview.data.operation.id,
          confirmation: runtimeReview.data.confirmation,
        });
      }
      for (const variable of parseSetupVariables(variables)) {
        if (savedVariables.current.has(variable.key)) continue;
        await createVarMutation.mutateAsync({
          appId: created.current,
          payload: variable,
        });
        savedVariables.current.add(variable.key);
      }
      if (deploy) {
        const result = await triggerMutation.mutateAsync({ serviceId: created.current });
        setDeploymentId(result.data.id);
      } else {
        props.onOpenChange(false);
      }
      setApplySuccess(true);
    } catch (err) {
      const errorObj = err instanceof Error ? err : new Error('Failed to apply setup');
      setApplyError(errorObj);
      setError(
        `${created.current ? 'Application saved. Retry to finish configuring this same application. ' : ''}${errorObj.message}`
      );
      throw errorObj;
    } finally {
      setApplyPending(false);
    }
  };
  const apply = {
    isPending: applyPending,
    isError: Boolean(applyError),
    isSuccess: applySuccess,
    error: applyError,
    mutateAsync: applyAsync,
    mutate: (deploy: boolean) => {
      void applyAsync(deploy).catch(() => {});
    },
  };
  return {
    projectId,
    environmentId,
    projects,
    environments,
    project,
    serverId,
    clusters,
    registries,
    destination,
    destinationSummary: describeDestination(destination, serverId),
    runtimeTarget: toRuntimeTarget(destination),
    source,
    draft,
    variables,
    review,
    error,
    detection,
    deploymentId,
    inspect,
    apply,
    payload,
    locked: !!created.current || apply.isPending,
    update,
    setVariables: (value: string) => {
      setVariables(value);
      setReview(false);
    },
    setSource: (value: 'git' | 'image') => {
      requestSequence.current++;
      setSource(value);
      setReview(false);
    },
    setProjectId: (id: string) => {
      requestSequence.current++;
      setProjectId(id);
      setEnvironment('');
      setReview(false);
    },
    setDestination: (next: SetupDestination) => {
      requestSequence.current++;
      setDestination(next);
      setReview(false);
    },
    setEnvironment: (id: string) => {
      setEnvironment(id);
      setReview(false);
    },
    edit: () => setReview(false),
    prepareReview: () => {
      try {
        validate();
        setError('');
        setReview(true);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Invalid setup');
      }
    },
  };
}
