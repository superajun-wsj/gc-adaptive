// Copyright 2026 ByteDance
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package gcadaptive

import (
	"math"
	"os"
	"strconv"
)

/*
```python
#!/usr/bin/env python3
# -*- coding: utf-8 -*-
import argparse
import numpy as np
import plotly.graph_objects as go

def sigmoid_mapped(x, k, target, min_val, max_val):

	# Standard sigmoid function mapped to [min_val, max_val]
	raw = 1 / (1 + np.exp(-k * (x - target)))
	return min_val + 2 * (raw - 0.5) * (max_val - min_val)

def exp_approx_vec(x):

	# Polynomial-based exp(x) approximation for vector inputs
	LN2 = 0.6931471805599453
	MIN_EXP = 1e-14

	x = np.array(x, dtype=np.float64)

	# Range reduction: x = k * ln(2) + r
	k = np.floor(-x / LN2).astype(int)
	r = x + k * LN2

	# 5th-order Taylor expansion for exp(r)
	y = 1 + r * (1 + r * (0.5 + r * (1.0 / 6.0 + r * (1.0 / 24.0 + r * (1.0 / 120.0)))))

	# Reconstruct exp(x) = exp(r) * 2^(-k)
	y = y * np.power(0.5, k)
	y = np.maximum(y, MIN_EXP)
	return y

def approximate_sigmoid_mapped(x, k, target, min_val, max_val):

	# Sigmoid mapping using exp approximation
	raw = 1 / (1 + exp_approx_vec(-k * (x - target)))
	return min_val + 2 * (raw - 0.5) * (max_val - min_val)

def calc_app_cpu_rate(gc_cpu_rate, gc_throughput):

	# Compute application CPU utilization based on GC CPU rate and GC throughput
	return (gc_cpu_rate * gc_throughput) / (1 - gc_throughput)

def theory_max_throughput(gc_cpu_rate):

	# Theoretical upper bound of GC throughput
	return 1 - gc_cpu_rate

def main():

	# -------------------------
	# Argument parsing
	# -------------------------
	parser = argparse.ArgumentParser(description="GC Throughput Visualization")
	parser.add_argument("--k", type=float, default=4.0)
	parser.add_argument("--target", type=float, default=0.0)
	parser.add_argument("--min", dest="min_val", type=float, default=0.5)
	parser.add_argument("--max", dest="max_val", type=float, default=0.95)
	parser.add_argument("--x-max", type=float, default=10.0)
	args = parser.parse_args()

	if args.max_val <= args.min_val:
	    raise ValueError("max must be greater than min")

	# X-axis: GC CPU overhead rate (percentage)
	gc_cpu_rate = np.linspace(0, args.x_max, 1000)

	# GC throughput modeled by sigmoid mapping
	gc_throughput = sigmoid_mapped(
	    gc_cpu_rate, args.k, args.target, args.min_val, args.max_val
	)

	# Theoretical throughput upper bound
	max_throughput = theory_max_throughput(gc_cpu_rate / 100)

	# Application CPU utilization
	app_cpu_rate = calc_app_cpu_rate(
	    gc_cpu_rate / 100,
	    np.minimum(gc_throughput, max_throughput),
	)

	# GC-to-App CPU utilization ratio
	gc_app_ratio = (gc_cpu_rate / 100) / np.maximum(app_cpu_rate, 1e-6)

	fig = go.Figure()

	# =========================
	# Primary curves
	# =========================
	fig.add_trace(
	    go.Scatter(
	        x=gc_cpu_rate,
	        y=gc_throughput,
	        mode="lines",
	        name="GC Throughput (GC / (GC + App))",
	        line=dict(width=3),
	        hovertemplate="GC Throughput: %{y:.2%}<extra></extra>",
	    )
	)

	fig.add_trace(
	    go.Scatter(
	        x=gc_cpu_rate,
	        y=app_cpu_rate,
	        mode="lines",
	        name="App CPU Utilization (App / Total)",
	        line=dict(width=2, dash="dot"),
	        hovertemplate="App CPU Utilization: %{y:.2%}<extra></extra>",
	    )
	)

	# =========================
	# GC-to-App ratio (right Y-axis)
	# =========================
	fig.add_trace(
	    go.Scatter(
	        x=gc_cpu_rate,
	        y=gc_app_ratio,
	        mode="lines",
	        name="GC/App CPU Ratio",
	        line=dict(width=2, dash="dash"),
	        yaxis="y2",
	        hovertemplate="GC/App Ratio: %{y:.2%}<extra></extra>",
	    )
	)

	# =========================
	# Theoretical upper bound
	# =========================
	fig.add_trace(
	    go.Scatter(
	        x=gc_cpu_rate,
	        y=max_throughput,
	        mode="lines",
	        name="Theoretical Upper Bound",
	        line=dict(width=1.5, dash="dot"),
	        opacity=0.5,
	        hovertemplate="Theoretical Upper Bound: %{y:.2%}<extra></extra>",
	    )
	)

	# =========================
	# Reference lines (left axis)
	# =========================
	for y in [0.5, 0.75, 0.9]:
	    fig.add_hline(
	        y=y,
	        line=dict(color="gray", width=1, dash="dot"),
	        opacity=0.4,
	    )

	# =========================
	# Reference lines (right axis: GC/App ratio)
	# =========================
	for y in [0.1, 0.25, 0.5, 1.0]:
	    fig.add_hline(
	        y=y,
	        yref="y2",
	        line=dict(color="red", width=1, dash="dot"),
	        opacity=0.25,
	    )

	# =========================
	# Recommended operating region
	# =========================
	fig.add_vrect(
	    x0=0,
	    x1=5,
	    fillcolor="LightGreen",
	    opacity=0.08,
	    layer="below",
	    line_width=0,
	)

	fig.update_layout(
	    title=f"GC Throughput Simulation (Sigmoid K = {args.k})",
	    xaxis_title="GC CPU Overhead Rate (%)",
	    yaxis_title="Rate",
	    yaxis=dict(
	        tickformat=".0%",
	        dtick=0.05,
	        showgrid=True,
	        gridwidth=1,
	        griddash="dot",
	    ),
	    yaxis2=dict(
	        title="GC/App Ratio",
	        overlaying="y",
	        side="right",
	        showgrid=False,
	    ),
	    xaxis=dict(
	        ticksuffix="%",
	        dtick=1,
	        showgrid=True,
	        gridwidth=1,
	        griddash="dot",
	    ),
	    hovermode="x unified",
	    template="plotly_white",
	)

	fig.show()

if __name__ == "__main__":

	main()
*/
const (
	// Defalut K value for sigmoid function in gc throughput goal adjustment
	sigmoidKDefaultValue = 3.0
)

// GC_ADAPTIVE_SIGMOID_K defines the K value for the sigmoid function used in GC throughput goal adjustment.
func readSIGMOIDKVALUE() float64 {
	p := os.Getenv("GC_ADAPTIVE_SIGMOID_K")
	if f, err := strconv.Atoi(p); err == nil && f > 0 {
		return float64(f)
	}
	return sigmoidKDefaultValue
}

// sigmoid K value for gc throughput goal adjustment.
var sigmoidKValue float64 = readSIGMOIDKVALUE()

// assume target is 0, in the case y = 0.50 when x = 0.
// we will linearly map x from sigmod function output range (0.50,1.00) to (min, max).
func sigmoidLinearMapping(x float64, k float64, max float64, min float64) float64 {
	y := 1.0 / (1.0 + math.Exp(-k*(x-0.0)))
	// because target is always 0, so y is 0.50 when x is 0.
	return min + 2*(y-0.50)*(max-min)
}

// computeGCThroughputGoal computes the GC throughput goal based on the GC CPU fraction.
// It uses a sigmoid-based linear mapping to determine the throughput goal
// according to the gcCpuFraction value.
func computeGCThroughputGoal(gcCpuFraction float64, upper float64, lower float64) float64 {
	return sigmoidLinearMapping(
		gcCpuFraction,
		sigmoidKValue,
		upper/100,
		lower/100) * 100.0
}
