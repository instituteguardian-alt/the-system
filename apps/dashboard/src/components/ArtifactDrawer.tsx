type Artifact = {
  artifact_id: string;
  size_bytes: number;
  checksum: string;
};

export function ArtifactDrawer({ artifact }: { artifact: Artifact | null }) {
  if (!artifact) return null;
  return (
    <div className="panel">
      <h2>Artifact</h2>
      <p><strong>ID:</strong> <code>{artifact.artifact_id}</code></p>
      <p><strong>Size:</strong> {artifact.size_bytes} bytes</p>
      <p><strong>Checksum:</strong> <code>{artifact.checksum}</code></p>
    </div>
  );
}
