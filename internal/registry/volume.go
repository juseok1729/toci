package registry

import (
	"context"

	"github.com/oracle/oci-go-sdk/v65/core"
	"toci/internal/clients"
)

// BlockVolumeResource and BootVolumeResource list the compartment's block
// and boot volumes. Unlike ListFileSystems, ListVolumes/ListBootVolumes
// take AvailabilityDomain as an optional filter, so one paginated call
// covers the whole region.

type BlockVolumeResource struct {
	factory *clients.Factory
}

func NewBlockVolumeResource(f *clients.Factory) *BlockVolumeResource {
	return &BlockVolumeResource{factory: f}
}

func (r *BlockVolumeResource) Key() string   { return "block-volume" }
func (r *BlockVolumeResource) Label() string { return "Block Volumes" }

func (r *BlockVolumeResource) Columns() []Column {
	v := func(row Row) core.Volume { return row.Raw.(core.Volume) }
	return []Column{
		{Header: "NAME", Width: 30, Get: func(row Row) string { return deref(v(row).DisplayName) }},
		{Header: "STATE", Width: 12, Get: func(row Row) string { return stateLabel(v(row).LifecycleState) }},
		{Header: "AD", Width: 16, Get: func(row Row) string { return deref(v(row).AvailabilityDomain) }},
		{Header: "SIZE(GB)", Width: 10, Get: func(row Row) string { return int64String(v(row).SizeInGBs) }},
		{Header: "VPUS/GB", Width: 8, Get: func(row Row) string { return int64String(v(row).VpusPerGB) }},
	}
}

func (r *BlockVolumeResource) List(ctx context.Context, s Scope, page string) ([]Row, string, error) {
	client, err := r.factory.Blockstorage(s.Region)
	if err != nil {
		return nil, "", err
	}
	req := core.ListVolumesRequest{CompartmentId: &s.CompartmentID}
	if page != "" {
		req.Page = &page
	}
	resp, err := client.ListVolumes(ctx, req)
	if err != nil {
		return nil, "", err
	}
	rows := make([]Row, 0, len(resp.Items))
	for _, vol := range resp.Items {
		rows = append(rows, Row{ID: deref(vol.Id), Name: deref(vol.DisplayName), TimeCreated: timeOf(vol.TimeCreated), Raw: vol})
	}
	return rows, deref(resp.OpcNextPage), nil
}

type BootVolumeResource struct {
	factory *clients.Factory
}

func NewBootVolumeResource(f *clients.Factory) *BootVolumeResource {
	return &BootVolumeResource{factory: f}
}

func (r *BootVolumeResource) Key() string   { return "boot-volume" }
func (r *BootVolumeResource) Label() string { return "Boot Volumes" }

func (r *BootVolumeResource) Columns() []Column {
	v := func(row Row) core.BootVolume { return row.Raw.(core.BootVolume) }
	return []Column{
		{Header: "NAME", Width: 30, Get: func(row Row) string { return deref(v(row).DisplayName) }},
		{Header: "STATE", Width: 12, Get: func(row Row) string { return stateLabel(v(row).LifecycleState) }},
		{Header: "AD", Width: 16, Get: func(row Row) string { return deref(v(row).AvailabilityDomain) }},
		{Header: "SIZE(GB)", Width: 10, Get: func(row Row) string { return int64String(v(row).SizeInGBs) }},
		{Header: "VPUS/GB", Width: 8, Get: func(row Row) string { return int64String(v(row).VpusPerGB) }},
	}
}

func (r *BootVolumeResource) List(ctx context.Context, s Scope, page string) ([]Row, string, error) {
	client, err := r.factory.Blockstorage(s.Region)
	if err != nil {
		return nil, "", err
	}
	req := core.ListBootVolumesRequest{CompartmentId: &s.CompartmentID}
	if page != "" {
		req.Page = &page
	}
	resp, err := client.ListBootVolumes(ctx, req)
	if err != nil {
		return nil, "", err
	}
	rows := make([]Row, 0, len(resp.Items))
	for _, vol := range resp.Items {
		rows = append(rows, Row{ID: deref(vol.Id), Name: deref(vol.DisplayName), TimeCreated: timeOf(vol.TimeCreated), Raw: vol})
	}
	return rows, deref(resp.OpcNextPage), nil
}
