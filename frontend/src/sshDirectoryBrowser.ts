import { BrowseSSHDirectories } from '../bindings/github.com/xswt442-cmd/DiggerTerm/internal/desktop/sessionservice'

export interface SSHDirectoryListing {
  path: string
  directories: string[]
  truncated: boolean
}

// Requires a matching desktop GUI/daemon version.
export async function browseSSHDirectories(sessionId: string, directory: string): Promise<SSHDirectoryListing> {
  const listing = await BrowseSSHDirectories(sessionId, directory)
  return {
    path: listing.path,
    directories: listing.directories ?? [],
    truncated: listing.truncated,
  }
}
