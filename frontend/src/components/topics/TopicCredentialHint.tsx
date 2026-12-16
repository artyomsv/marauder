interface TopicCredentialHintProps {
  match: {
    display_name: string;
    requires_credentials: boolean;
    credentials_optional: boolean;
  };
  hasCredential: boolean;
}

// Says whether the detected tracker needs an account, and whether the user
// has one. Renders nothing for a tracker without accounts.
export function TopicCredentialHint({ match, hasCredential }: TopicCredentialHintProps) {
  if (!match.requires_credentials && !match.credentials_optional) return null;
  if (hasCredential) {
    return (
      <div className="rounded-md border border-success/40 bg-success/10 px-3 py-2 text-xs text-success">
        ✓ Using your {match.display_name} account.
      </div>
    );
  }
  if (match.requires_credentials) {
    return (
      <div className="rounded-md border border-warning/40 bg-warning/10 px-3 py-2 text-xs text-warning">
        This tracker requires login credentials.{" "}
        <a href="/accounts" className="font-semibold underline-offset-4 hover:underline">
          Add a {match.display_name} account →
        </a>
      </div>
    );
  }
  return (
    <div className="rounded-md border border-border bg-muted/50 px-3 py-2 text-xs text-muted-foreground">
      Works without an account. Optionally{" "}
      <a href="/accounts" className="font-semibold underline-offset-4 hover:underline">
        add a {match.display_name} account →
      </a>{" "}
      to enable .torrent downloads.
    </div>
  );
}
