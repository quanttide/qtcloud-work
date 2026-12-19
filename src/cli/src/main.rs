//! 入口：声明模块，把命令行交给 `cli` 模块。

mod adapters;
mod artifact;
mod audit;
mod catalog;
mod chat;
mod cli;
mod clock;
mod config;
mod criterion;
mod error;
mod events;
mod executor;
mod fields;
mod health;
mod help;
mod ids;
mod material;
mod order;
mod outcome;
mod paths;
mod prompts;
mod remote;
mod search;
mod sha1;
mod workers;
mod workflow;
mod workspace;

fn main() {
    std::process::exit(cli::run_from_env());
}
