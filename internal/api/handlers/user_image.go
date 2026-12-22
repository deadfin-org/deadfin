// SPDX-License-Identifier: GPL-2.0-only

package handlers

import (
	"net/http"
	"strconv"

	"github.com/deadfin-org/deadfin/internal/api/bind"
	"github.com/deadfin-org/deadfin/internal/api/middleware"
	"github.com/deadfin-org/deadfin/internal/api/router"
	"github.com/deadfin-org/deadfin/internal/dto"
	"github.com/go-chi/chi/v5"
)

// userImageQuery binds the GET/HEAD /UserImage parameter set. userId selects
// the profile owner; tag and format only shape a 200 response, and no
// reachable state produces one, so they are accepted and unused.
type userImageQuery struct {
	UserID *dto.UUID `query:"userId"`
	Tag    *string   `query:"tag"`
	Format *string   `query:"format"`
}

// RegisterUserImage registers GET/HEAD /UserImage with stock wire behavior for
// the current data model.
//
// The routes are anonymous so the login user picker loads profile images
// before authentication (upstream marks the action [AllowAnonymous]; the same
// reasoning applies to item-image serving in images.go). The authorizer
// installs no identity on anonymous routes, so the identity fallback is
// inert today; it stays so behavior upgrades if identity ever reaches
// anonymous routes.
//
// Deadfin stores no profile image, so every reachable request ends in the 400
// branch (absent or all-zero userId) or the 404 branch (a userId that names no
// stored image). The handler takes no dependencies, so the route-ledger
// composition needs only the registration call.
func RegisterUserImage(rt *router.Router) {
	h := http.HandlerFunc(serveUserImage)

	rt.Handle(http.MethodGet, "/UserImage", router.Route{OperationID: "GetUserImage", Anonymous: true}, h)
	rt.Handle(http.MethodHead, "/UserImage", router.Route{OperationID: "HeadUserImage", Anonymous: true}, h)

	// Legacy user-scoped aliases. Upstream keeps them with
	// [Obsolete("Kept for backwards compatibility")] and forwards the route
	// userId, tag and format to GetUserImage; the image type and index only
	// have to bind.
	legacy := http.HandlerFunc(serveUserImageLegacy)
	rt.Handle(http.MethodGet, "/Users/{userId}/Images/{imageType}", router.Route{OperationID: "SHADOW:GetUserImageLegacy", Anonymous: true}, legacy)
	rt.Handle(http.MethodGet, "/Users/{userId}/Images/{imageType}/{imageIndex}", router.Route{OperationID: "SHADOW:GetUserImageByIndexLegacy", Anonymous: true}, legacy)
}

// serveUserImage answers GET/HEAD /UserImage. It matches stock behavior for a
// server whose users carry no profile image: an absent or all-zero effective
// userId returns 400, and any other userId returns 404.
func serveUserImage(w http.ResponseWriter, r *http.Request) {
	var query userImageQuery
	if err := bind.QueryRequest(r, &query); err != nil {
		badRequest(w)
		return
	}

	serveUserImageFor(w, r, query.UserID)
}

// serveUserImageLegacy answers GET /Users/{userId}/Images/{imageType}[/{imageIndex}].
// The route userId replaces the userId query parameter. An unknown image type
// or a non-integer index fails model binding upstream and returns 400.
func serveUserImageLegacy(w http.ResponseWriter, r *http.Request) {
	var query userImageQuery
	if err := bind.QueryRequest(r, &query); err != nil {
		badRequest(w)
		return
	}
	userID, err := dto.ParseUUID(chi.URLParam(r, "userId"))
	if err != nil {
		badRequest(w)
		return
	}
	if _, ok := parseImageType(chi.URLParam(r, "imageType")); !ok {
		badRequest(w)
		return
	}
	if raw := chi.URLParam(r, "imageIndex"); raw != "" {
		if _, err := strconv.ParseInt(raw, 10, 32); err != nil {
			badRequest(w)
			return
		}
	}
	serveUserImageFor(w, r, &userID)
}

func serveUserImageFor(w http.ResponseWriter, r *http.Request, requested *dto.UUID) {
	var effectiveID dto.UUID
	if requested != nil {
		effectiveID = *requested
	} else if identity, ok := middleware.IdentityFromContext(r.Context()); ok && identity.Authenticated {
		effectiveID = identity.UserID
	}

	if effectiveID.IsNil() {
		http.Error(w, "UserId is required if unauthenticated", http.StatusBadRequest)
		return
	}

	http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
}
