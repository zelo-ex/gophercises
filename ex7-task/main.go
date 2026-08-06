package main

import (
	"fmt"
	"log"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/boltdb/bolt"
	"github.com/spf13/cobra"
)

type task struct {
	id     int
	name   string
	status string
}

var db *bolt.DB
var taskBucket = []byte("tasks")
var statusBucket = []byte("status")

var rootCmd = &cobra.Command{
	Use:   "task",
	Short: "A personal task manager",
	Long: `task is a CLI task manager that helps you organize your work.

Store tasks locally with priorities, mark them complete, and keep
track of your productivity over time.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		err := loadDB()
		if err != nil {
			log.Fatal(err)
		}
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		err := db.Close()
		if err != nil {
			log.Fatal(err)
		}
	},
}

var addCmd = &cobra.Command{
	Use:   "add [description]",
	Short: "Add a new task",
	Long:  "Add a new task with description and optional priority (high, medium, low)",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		str := strings.Join(args, " ")
		_, err := addTask(str)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Added \"%s\" to your task list.\n", str)
	},
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Long:  "List tasks with optional filtering by completion status",
	Run: func(cmd *cobra.Command, args []string) {
		list, err := listTasks()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("You have the following tasks:")
		for _, elem := range list {
			fmt.Printf("%d. %s\n", elem.id, elem.name)
		}
	},
}

var doCmd = &cobra.Command{
	Use:   "do [task-id]",
	Short: "mark a task as done",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		for _, id := range args {
			tid, err := strconv.Atoi(id)
			if err != nil {
				log.Fatal(err)
			}
			task, err := completeTask(tid)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("You have completed the \"%s\" task.\n",
				task.name)
		}
	},
}

var rmCmd = &cobra.Command{
	Use:   "rm [task-id]",
	Short: "remove a task",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		for _, id := range args {
			tid, err := strconv.Atoi(id)
			if err != nil {
				log.Fatal(err)
			}
			task, err := removeTask(tid)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("You have deleted the \"%s\" task.\n",
				task.name)
		}
	},
}

var completedCmd = &cobra.Command{
	Use:   "completed",
	Short: "List completed tasks",
	Run: func(cmd *cobra.Command, args []string) {
		list, err := listTasks()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("You have finished the following tasks today:")
		for _, elem := range list {
			if elem.status != "done" {
				continue
			}
			fmt.Printf("- %s\n", elem.name)
		}
	},
}

func init() {
	rootCmd.AddCommand(addCmd, listCmd, doCmd, rmCmd, completedCmd)
}

func loadDB() error {
	homePath, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	db, err = bolt.Open(path.Join(homePath, "bolt.db"), 0600,
		&bolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		return err
	}
	return db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists(taskBucket)
		if err != nil {
			return err
		}
		_, err = tx.CreateBucketIfNotExists(statusBucket)
		return err
	})
}

func addTask(task string) (id int, err error) {
	err = db.Update(func(tx *bolt.Tx) error {
		bTask := tx.Bucket(taskBucket)
		id64, _ := bTask.NextSequence()
		id = int(id64)
		key := []byte(strconv.Itoa(id))
		err = bTask.Put(key, []byte(task))
		if err != nil {
			return err
		}
		bStatus := tx.Bucket(statusBucket)
		id64, _ = bStatus.NextSequence()
		id = int(id64)
		key = []byte(strconv.Itoa(id))
		err = bStatus.Put(key, []byte("todo"))
		return err
	})
	if err != nil {
		return -1, err
	}
	return id, nil
}

func listTasks() (list []task, err error) {
	err = db.View(func(tx *bolt.Tx) error {
		bTask := tx.Bucket(taskBucket)
		err = bTask.ForEach(func(k, v []byte) error {
			id, err := strconv.Atoi(string(k))
			if err != nil {
				return err
			}
			child := task{id: id, name: string(v)}
			list = append(list, child)
			return nil
		})
		if err != nil {
			return err
		}
		bStatus := tx.Bucket(statusBucket)
		cnt := 0
		err = bStatus.ForEach(func(k, v []byte) error {
			list[cnt].status = string(v)
			cnt++
			return nil
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return list, nil
}

func completeTask(id int) (t task, err error) {
	err = db.Update(func(tx *bolt.Tx) error {
		bStatus := tx.Bucket(statusBucket)
		err = bStatus.Put([]byte(strconv.Itoa(id)), []byte("done"))
		return err
	})
	if err != nil {
		return task{}, err
	}
	t = task{id: id, status: "done"}
	err = db.View(func(tx *bolt.Tx) error {
		bTask := tx.Bucket(taskBucket)
		t.name = string(bTask.Get([]byte(strconv.Itoa(id))))
		return nil
	})
	return t, err
}

func removeTask(id int) (t task, err error) {
	err = db.Update(func(tx *bolt.Tx) error {
		bStatus := tx.Bucket(statusBucket)
		err = bStatus.Delete([]byte(strconv.Itoa(id)))
		return err
	})
	if err != nil {
		return task{}, err
	}
	t = task{id: id, status: "removed"}
	err = db.Update(func(tx *bolt.Tx) error {
		bTask := tx.Bucket(taskBucket)
		t.name = string(bTask.Get([]byte(strconv.Itoa(id))))
		err = bTask.Delete([]byte(strconv.Itoa(id)))
		return err
	})
	if err != nil {
		return task{}, err
	}
	return t, nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
