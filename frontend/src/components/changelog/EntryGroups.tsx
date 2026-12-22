import { useT } from "@/i18n";
import { groupEntries, type ChangelogRelease } from "@/lib/changelog/whats-new";

interface EntryGroupsProps {
  releases: ChangelogRelease[];
  /** Lines shown per group before "and N more". No limit when omitted. */
  maxPerGroup?: number;
  showRefs?: boolean;
}

/** GitHub redirects a pull request number under /issues/ to the pull request. */
function refUrl(ref: string): string {
  const [repo, number] = ref.split("#");
  return `https://github.com/${repo}/issues/${number}`;
}

/** The headlines of the given releases, grouped as Added, Changed, Security and Fixed. */
export function EntryGroups({ releases, maxPerGroup = Infinity, showRefs = false }: EntryGroupsProps) {
  const t = useT();
  return (
    <div className="space-y-4">
      {groupEntries(releases).map(({ key, entries }) => (
        <section key={key}>
          <h3 className="mb-1.5 font-mono text-xs uppercase tracking-wider text-primary">
            {t(`changelog.group.${key}`)}
          </h3>
          <ul className="list-disc space-y-1 pl-5 text-sm marker:text-muted-foreground">
            {entries.slice(0, maxPerGroup).map((entry) => (
              <li key={entry.headline}>
                {/* Headlines are English in every locale. */}
                <span lang="en">{entry.headline}</span>
                {showRefs &&
                  entry.refs.map((ref) => (
                    <a
                      key={ref}
                      href={refUrl(ref)}
                      target="_blank"
                      rel="noreferrer"
                      className="ml-2 font-mono text-xs text-muted-foreground underline-offset-4 hover:text-foreground hover:underline"
                    >
                      {ref}
                    </a>
                  ))}
              </li>
            ))}
            {entries.length > maxPerGroup && (
              <li className="list-none text-muted-foreground">
                {t("changelog.more", { count: entries.length - maxPerGroup })}
              </li>
            )}
          </ul>
        </section>
      ))}
    </div>
  );
}
