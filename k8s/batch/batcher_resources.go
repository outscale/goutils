/*
SPDX-FileCopyrightText: 2025 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package batch

import (
	"time"

	k8slog "github.com/outscale/goutils/k8s/log"
	"github.com/outscale/goutils/sdk/batch"
	"github.com/outscale/goutils/sdk/log"
	osc "github.com/outscale/osc-sdk-go/services/osc/v3"
)

var ErrNotFound = batch.ErrNotFound

type BatcherByID[R any] = batch.BatcherByID[R]

type BatcherSameQuery[Q, R any] = batch.BatcherSameQuery[Q, R]

func init() {
	log.Default = k8slog.Logger{}
}

func NewSnapshotBatcherByID(interval time.Duration, client osc.ClientInterface) *BatcherByID[osc.Snapshot] {
	return batch.NewSnapshotBatcherByID(interval, client)
}

func NewSnapshotBatcherSameQuery(interval time.Duration, client osc.ClientInterface) *BatcherSameQuery[osc.ReadSnapshotsRequest, osc.ReadSnapshotsResponse] {
	return batch.NewSnapshotBatcherSameQuery(interval, client)
}

func NewVolumeBatcherByID(interval time.Duration, client osc.ClientInterface) *BatcherByID[osc.Volume] {
	return batch.NewVolumeBatcherByID(interval, client)
}

func NewVolumeBatcherSameQuery(interval time.Duration, client osc.ClientInterface) *BatcherSameQuery[osc.ReadVolumesRequest, osc.ReadVolumesResponse] {
	return batch.NewVolumeBatcherSameQuery(interval, client)
}

func NewVmBatcherByID(interval time.Duration, client osc.ClientInterface) *BatcherByID[osc.Vm] {
	return batch.NewVmBatcherByID(interval, client)
}

func NewVmBatcherSameQuery(interval time.Duration, client osc.ClientInterface) *BatcherSameQuery[osc.ReadVmsRequest, osc.ReadVmsResponse] {
	return batch.NewVmBatcherSameQuery(interval, client)
}
