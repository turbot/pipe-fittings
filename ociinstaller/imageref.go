package ociinstaller

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/turbot/pipe-fittings/v2/app_specific"
)

const (
	DefaultImageTag  = "latest"
	DefaultImageOrg  = "turbot"
	DefaultImageType = "plugins"
)

// digestPattern is the only digest form accepted: sha256 and 64 lowercase hex digits
var digestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// displayDigestSuffix matches the file-system safe form of a digest, as it appears in a
// display ref or an installed plugin name (aws@sha256-<hex>)
var displayDigestSuffix = regexp.MustCompile(`@sha256-([0-9a-f]{64})$`)

// ImageRef a struct encapsulating a ref to an OCI image
type ImageRef struct {
	RequestedRef string
}

// NewImageRef creates and returns a New ImageRef
func NewImageRef(ref string) *ImageRef {
	ref = sanitizeRefStream(ref)
	// an installed plugin name carries the digest as sha256-<hex> (see DisplayImageRef):
	// read it back as the digest it stands for, so the name round-trips
	ref = displayDigestSuffix.ReplaceAllString(ref, "@sha256:$1")
	return &ImageRef{
		RequestedRef: ref,
	}
}

// IsDigest returns whether the ref pins the image by its OCI digest (aws@sha256:<64 hex>).
// A ref carrying a malformed digest is not a digest ref: Validate reports why.
func (r *ImageRef) IsDigest() bool {
	return digestPattern.MatchString(r.stream())
}

// Digest returns the digest the ref pins the image to (sha256:<64 hex>), or "" if it does not pin one
func (r *ImageRef) Digest() string {
	if r.IsDigest() {
		return r.stream()
	}
	return ""
}

// Validate returns an error if the ref carries a digest which is not sha256: followed by 64 lowercase hex digits.
// A ref with no digest is always valid.
func (r *ImageRef) Validate() error {
	stream := r.stream()
	if !strings.Contains(stream, ":") && !strings.HasPrefix(stream, "sha256") {
		// a tag, a version or a constraint - not a digest
		return nil
	}
	if !digestPattern.MatchString(stream) {
		return fmt.Errorf("invalid image digest %q in %q: expected the form sha256:<64 lowercase hex digits>", stream, r.RequestedRef)
	}
	if name := strings.TrimSuffix(r.RequestedRef, "@"+stream); strings.Contains(name, "@") {
		return fmt.Errorf("invalid image ref %q: a ref pinned by digest cannot also name a version (expected <image>@sha256:<64 lowercase hex digits>)", r.RequestedRef)
	}
	return nil
}

// stream returns the text after the last '@' in the requested ref (a version, a constraint or a digest)
func (r *ImageRef) stream() string {
	if i := strings.LastIndex(r.RequestedRef, "@"); i >= 0 {
		return r.RequestedRef[i+1:]
	}
	return ""
}

// ActualImageRef returns the actual, physical full image ref
// (ghcr.io/turbot/steampipe/plugins/turbot/aws:1.0.0)
func (r *ImageRef) ActualImageRef() string {
	ref := r.RequestedRef

	if !isDigestRef(ref) {
		ref = strings.ReplaceAll(ref, "@", ":")
	}

	fullRef := getFullImageRef(ref)

	if strings.HasPrefix(fullRef, app_specific.DefaultImageRepoDisplayURL) {
		fullRef = strings.ReplaceAll(fullRef, app_specific.DefaultImageRepoDisplayURL, app_specific.DefaultImageRepoActualURL)
	}

	return fullRef
}

// DisplayImageRef returns the "friendly" user-facing full image ref
// (hub.steampipe.io/plugins/turbot/aws@1.0.0)
func (r *ImageRef) DisplayImageRef() string {
	fullRef := r.ActualImageRef()

	// swap the registry first, so a ':' left in the registry host (a port) is not taken for a tag separator
	if strings.HasPrefix(fullRef, app_specific.DefaultImageRepoActualURL) {
		fullRef = strings.ReplaceAll(fullRef, app_specific.DefaultImageRepoActualURL, app_specific.DefaultImageRepoDisplayURL)
	}

	if isDigestRef(fullRef) {
		// make the digest file-system safe (sha256-<hex>)
		fullRef = strings.ReplaceAll(fullRef, "@sha256:", "@sha256-")
	}
	return strings.ReplaceAll(fullRef, ":", "@")
}

// DisplayImageRefConstraintOverride returns a "friendly" user-facing version of the image ref
// but with the version replaced by provided constraint
// (hub.steampipe.io/plugins/turbot/aws@^1.0)
// A ref pinned by digest keeps its digest: it has no constraint to override.
func (r *ImageRef) DisplayImageRefConstraintOverride(constraint string) string {
	dir := r.DisplayImageRef()
	if r.IsDigest() {
		return dir
	}
	s := strings.Split(dir, "@")
	return fmt.Sprintf("%s@%s", s[0], constraint)
}

func isDigestRef(ref string) bool {
	return strings.Contains(ref, "@sha256:")
}

// sanitizes the ref to exclude any 'v' prefix
// in the stream (if any)
func sanitizeRefStream(ref string) string {
	if !isDigestRef(ref) {
		splitByAt := strings.Split(ref, "@")
		if len(splitByAt) == 1 {
			// no stream mentioned
			return ref
		}
		// trim out the 'v' prefix
		splitByAt[1] = strings.TrimPrefix(splitByAt[1], "v")

		ref = strings.Join(splitByAt, "@")
	}
	return ref
}

// GetFriendlyName returns the minimum friendly name so that the original name can be rebuilt using preset defaults:
// hub.steampipe.io/plugins/turbot/aws@1.0.0    => aws@1.0.0
// hub.steampipe.io/plugins/turbot/aws@latest   => aws
// hub.steampipe.io/plugins/otherOrg/aws@latest => otherOrg/aws
// hub.steampipe.io/plugins/otherOrg/aws@1.0.0  => otherOrg/aws@1.0.0
// differentRegistry.com/otherOrg/aws@latest    => differentRegistry.com/otherOrg/aws@latest
// differentRegistry.com/otherOrg/aws@1.0.0     => differentRegistry.com/otherOrg/aws@1.0.0
func (r *ImageRef) GetFriendlyName() string {
	return getCondensedImageRef(r.DisplayImageRef())
}

func getCondensedImageRef(imageRef string) string {
	// if this is not from the default steampipe registry - DO NOT CONDENSE - return as is
	// (we are not aware of any conventions in the registry)
	if !strings.HasPrefix(imageRef, app_specific.DefaultImageRepoDisplayURL) {
		return imageRef
	}

	// So this is an image reference from the Steampipe HUB registry
	// remove the registry URL
	ref := strings.TrimPrefix(imageRef, app_specific.DefaultImageRepoDisplayURL)
	// remove the 'plugins' namespace where steampipe hub keeps the images
	ref = strings.TrimPrefix(ref, "/plugins/")
	// remove the default organization - "turbot"
	ref = strings.TrimPrefix(ref, DefaultImageOrg)
	// remove any leading '/'
	ref = strings.TrimPrefix(ref, "/")
	// remove the '@latest' tag (not others)
	ref = strings.TrimSuffix(ref, fmt.Sprintf("@%s", DefaultImageTag))

	return ref
}

// possible formats include
//		ghcr.io/turbot/steampipe/plugins/turbot/aws:1.0.0
//		ghcr.io/turbot/steampipe/plugins/turbot/aws@sha256:766389c9dd892132c7e7b9124f446b9599a80863d466cd1d333a167dedf2c2b1
//		turbot/aws:1.0.0
//		turbot/aws
//      dockerhub.org/myimage
//      dockerhub.org/myimage:mytag
//		aws:1.0.0
//		aws
//		ghcr.io/turbot/steampipe/plugins/turbot/aws@1.0.0
//		ghcr.io/turbot/steampipe/plugins/turbot/aws@sha256:766389c9dd892132c7e7b9124f446b9599a80863d466cd1d333a167dedf2c2b1
//		turbot/aws@1.0.0
//      dockerhub.org/myimage@mytag
//		aws@1.0.0
//		hub.steampipe.io/plugin/turbot/aws@1.0.0

func getFullImageRef(imagePath string) string {
	// the name of the image, and what follows it: the tag (default `latest`) or the digest
	name := imagePath
	suffix := ":" + DefaultImageTag
	if i := strings.Index(imagePath, "@sha256:"); i >= 0 {
		// a digest ref keeps its digest whole
		name, suffix = imagePath[:i], imagePath[i:]
	} else {
		// Get the tag, default to `latest`
		items := strings.Split(imagePath, ":")
		name = items[0]
		if len(items) > 1 {
			suffix = ":" + items[1]
		}
	}

	// Image path
	parts := strings.Split(name, "/")
	switch len(parts) {
	case 1: //ex:  aws
		return fmt.Sprintf("%s/%s/%s/%s%s", app_specific.DefaultImageRepoActualURL, DefaultImageType, DefaultImageOrg, parts[len(parts)-1], suffix)
	case 2: //ex:   turbot/aws OR dockerhub.com/my-image
		org := parts[len(parts)-2]
		if strings.Contains(org, ".") {
			return name + suffix
		}
		return fmt.Sprintf("%s/%s/%s/%s%s", app_specific.DefaultImageRepoActualURL, DefaultImageType, org, parts[len(parts)-1], suffix)
	default: //ex: ghcr.io/turbot/steampipe/plugins/turbot/aws
		return name + suffix
	}
}

func (r *ImageRef) IsFromTurbotHub() bool {

	return strings.HasPrefix(r.DisplayImageRef(), app_specific.PluginHub)
}

// GetOrgNameAndStream splits the full image reference into (org, name, constraint)
// Constraint will be either a SemVer version (1.2.3) or a SemVer constraint (^0.4)
func (r *ImageRef) GetOrgNameAndStream() (org, name, stream string) {
	// plugin.Name looks like `hub.steampipe.io/plugins/turbot/aws@latest`
	split := strings.Split(r.DisplayImageRef(), "/")
	pluginNameAndSuffix := strings.Split(split[len(split)-1], "@")
	// if the image is from the turbot hub, the org is the second last element in the split and the name is the last element
	if r.IsFromTurbotHub() {
		org = split[len(split)-2]
		name = pluginNameAndSuffix[0]
		stream = pluginNameAndSuffix[1]
	} else {
		org = strings.Join(split[0:len(split)-1], "/")
		name = pluginNameAndSuffix[0]
		stream = pluginNameAndSuffix[1]
	}

	return
}
