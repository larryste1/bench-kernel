// Zig kernel — Conway B3/S23, flat array, ping-pong, precomputed neighbor table.
//
// CLI: kernel-zig <rows> <cols> <seed-file> <steps> <output-file>

const std = @import("std");

const Dirs = [8][2]i8{
    .{ -1, -1 }, .{ -1, 0 }, .{ -1, 1 },
    .{ 0, -1 },                 .{ 0, 1 },
    .{ 1, -1 },  .{ 1, 0 },  .{ 1, 1 },
};

fn calcNeighbors(alloc: std.mem.Allocator, rows: usize, cols: usize) ![]i32 {
    const total = rows * cols;
    const ni = try alloc.alloc(i32, total * 8);
    for (0..rows) |r| {
        for (0..cols) |c| {
            const base = (r * cols + c) * 8;
            for (Dirs, 0..) |d, k| {
                // Use @mod for signed modulus (handles negative values correctly).
                const nr: usize = @intCast(@mod(@as(i64, @intCast(r)) + d[0] + @as(i64, @intCast(rows)), @as(i64, @intCast(rows))));
                const nc: usize = @intCast(@mod(@as(i64, @intCast(c)) + d[1] + @as(i64, @intCast(cols)), @as(i64, @intCast(cols))));
                ni[base + k] = @intCast(nr * cols + nc);
            }
        }
    }
    return ni;
}

fn stepOne(cur: []u8, next: []u8, ni: []i32) void {
    const total = cur.len;
    for (0..total) |i| {
        var count: u32 = 0;
        const base = i * 8;
        for (0..8) |k| {
            count += cur[@as(usize, @intCast(ni[base + k]))];
        }
        if (cur[i] == 1) {
            next[i] = if (count == 2 or count == 3) @as(u8, 1) else 0;
        } else {
            next[i] = if (count == 3) @as(u8, 1) else 0;
        }
    }
}

pub fn main() !void {
    var arena = std.heap.ArenaAllocator.init(std.heap.page_allocator);
    defer arena.deinit();
    const alloc = arena.allocator();

    const args = try std.process.argsAlloc(alloc);
    if (args.len != 6) {
        std.debug.print("usage: {s} <rows> <cols> <seed-file> <steps> <output-file>\n", .{args[0]});
        std.process.exit(1);
    }

    const rows = try std.fmt.parseInt(usize, args[1], 10);
    const cols = try std.fmt.parseInt(usize, args[2], 10);
    const steps = try std.fmt.parseInt(usize, args[4], 10);
    const total = rows * cols;

    const seed = try std.fs.cwd().readFileAlloc(alloc, args[3], total);
    var cur = try alloc.alloc(u8, total);
    var next = try alloc.alloc(u8, total);
    @memcpy(cur, seed);
    @memcpy(next, cur);

    const ni = try calcNeighbors(alloc, rows, cols);

    const start = std.time.Instant.now() catch unreachable;
    for (0..steps) |_| {
        stepOne(cur, next, ni);
        std.mem.swap([]u8, &cur, &next);
    }
    const end = std.time.Instant.now() catch unreachable;
    const us = end.since(start) / std.time.ns_per_us;

    var out_buf: [100]u8 = undefined;
    const out_str = try std.fmt.bufPrint(&out_buf, "{d}\n", .{us});
    try std.fs.cwd().writeFile(.{ .sub_path = args[5], .data = out_str });
}
