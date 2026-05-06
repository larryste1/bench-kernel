// Rust kernel — Conway B3/S23, flat Vec<u8>, ping-pong, precomputed neighbor table.
//
// CLI: kernel-rs <rows> <cols> <seed-file> <steps> <output-file>

use std::env;
use std::fs;
use std::io::{self, Write};
use std::time::Instant;

fn calc_neighbors(rows: usize, cols: usize) -> Vec<i32> {
    let dirs: [(i32, i32); 8] = [
        (-1, -1), (-1, 0), (-1, 1),
        (0, -1),           (0, 1),
        (1, -1),  (1, 0),  (1, 1),
    ];
    let total = rows * cols;
    let mut ni = vec![0i32; total * 8];
    for r in 0..rows {
        for c in 0..cols {
            let base = (r * cols + c) * 8;
            for k in 0..8 {
                let nr = ((r as i32 + dirs[k].0 + rows as i32) % rows as i32) as usize;
                let nc = ((c as i32 + dirs[k].1 + cols as i32) % cols as i32) as usize;
                ni[base + k] = (nr * cols + nc) as i32;
            }
        }
    }
    ni
}

fn step_one(cur: &[u8], next: &mut [u8], ni: &[i32]) {
    let total = cur.len();
    for i in 0..total {
        let base = i * 8;
        let mut count = 0u32;
        for k in 0..8 {
            count += cur[ni[base + k] as usize] as u32;
        }
        if cur[i] == 1 {
            next[i] = if count == 2 || count == 3 { 1 } else { 0 };
        } else {
            next[i] = if count == 3 { 1 } else { 0 };
        }
    }
}

fn main() -> io::Result<()> {
    let args: Vec<String> = env::args().collect();
    if args.len() != 6 {
        eprintln!("usage: {} <rows> <cols> <seed-file> <steps> <output-file>", args[0]);
        std::process::exit(1);
    }
    let rows: usize = args[1].parse().expect("bad rows");
    let cols: usize = args[2].parse().expect("bad cols");
    let steps: usize = args[4].parse().expect("bad steps");
    let total = rows * cols;

    let seed = fs::read(&args[3])?;
    assert_eq!(seed.len(), total, "seed size mismatch");

    let mut cur = seed;
    let mut next = cur.clone();

    let ni = calc_neighbors(rows, cols);

    let start = Instant::now();
    for _ in 0..steps {
        step_one(&cur, &mut next, &ni);
        std::mem::swap(&mut cur, &mut next);
    }
    let us = start.elapsed().as_micros();

    let mut f = fs::File::create(&args[5])?;
    writeln!(f, "{}", us)?;

    Ok(())
}
